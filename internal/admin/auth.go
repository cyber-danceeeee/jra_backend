package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"jra/internal/database"
)

const cookieName = "jra_admin_session"
const sessionLifetime = 8 * time.Hour

func db(c *gin.Context) *gorm.DB { return database.GetDB().WithContext(c.Request.Context()) }

func Register(group *gin.RouterGroup) {
	g := group.Group("/admin")
	g.POST("/login", login)
	secured := g.Group("", requireAdmin())
	secured.GET("/session", session)
	secured.POST("/logout", requireMutation(), logout)
	secured.GET("/overview", overview)
	secured.GET("/users", users)
	secured.GET("/users/:id", userDetail)
	secured.GET("/users/:id/movements", userMovements)
	secured.GET("/users/:id/bets", userBets)
	secured.POST("/users", requireMutation(), createUser)
	secured.PUT("/users/:id", requireMutation(), updateUser)
	secured.POST("/users/:id/credentials/reset", requireMutation(), resetUserCredentials)
	secured.DELETE("/users/:id", requireMutation(), deleteUser)
	secured.GET("/deposits", deposits)
	secured.POST("/deposits/:id/approve", requireMutation(), approveDeposit)
	secured.POST("/deposits/:id/reject", requireMutation(), rejectDeposit)
	secured.GET("/wallet/movements", movements)
	secured.POST("/wallet/adjustments", requireMutation(), adjustWallet)
	secured.GET("/bets", bets)
	secured.PUT("/bets/:id", requireMutation(), updateBet)
	secured.GET("/races", races)
	secured.PUT("/races/:id/result", requireMutation(), saveResult)
	secured.POST("/races/:id/settle", requireMutation(), settleRace)
	secured.GET("/settings", settings)
	secured.PUT("/settings", requireMutation(), updateSettings)
	secured.GET("/audit", audit)
}

func login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&input) != nil || input.Username == "" || input.Password == "" {
		fail(c, http.StatusBadRequest, "請輸入帳號與密碼")
		return
	}
	var account struct {
		ID           uint64
		DisplayName  string
		PasswordHash string
	}
	if err := db(c).Raw("SELECT id, display_name, password_hash FROM jra_admin_users WHERE username=? AND deleted_at IS NULL LIMIT 1", input.Username).Scan(&account).Error; err != nil {
		fail(c, 500, "無法登入")
		return
	}
	if account.ID == 0 || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(input.Password)) != nil {
		fail(c, 401, "帳號或密碼錯誤")
		return
	}
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		fail(c, 500, "無法登入")
		return
	}
	token := hex.EncodeToString(bytes)
	digest := sha256.Sum256([]byte(token))
	expires := time.Now().UTC().Add(sessionLifetime)
	if err := db(c).Exec("INSERT INTO jra_admin_sessions (admin_id, token_hash, expires_at) VALUES (?,?,?)", account.ID, hex.EncodeToString(digest[:]), expires).Error; err != nil {
		fail(c, 500, "無法登入")
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, token, int(sessionLifetime.Seconds()), "/api/v1/admin", "", c.Request.TLS != nil, true)
	c.JSON(200, gin.H{"admin": gin.H{"id": account.ID, "displayName": account.DisplayName}})
}

func requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil || len(token) != 64 {
			fail(c, 401, "請先登入管理後台")
			c.Abort()
			return
		}
		digest := sha256.Sum256([]byte(token))
		var row struct {
			ID          uint64
			DisplayName string
		}
		err = db(c).Raw(`SELECT a.id, a.display_name FROM jra_admin_sessions s JOIN jra_admin_users a ON a.id=s.admin_id
    WHERE s.token_hash=? AND s.deleted_at IS NULL AND s.expires_at>UTC_TIMESTAMP(3) AND a.deleted_at IS NULL LIMIT 1`, hex.EncodeToString(digest[:])).Scan(&row).Error
		if err != nil || row.ID == 0 {
			fail(c, 401, "管理登入已失效")
			c.Abort()
			return
		}
		c.Set("adminID", row.ID)
		c.Set("adminName", row.DisplayName)
		c.Next()
	}
}

func requireMutation() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-Admin-Request") != "1" {
			fail(c, 403, "無效的管理請求")
			c.Abort()
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || parsed.Host != c.Request.Host || (parsed.Scheme != "http" && parsed.Scheme != "https") {
				fail(c, 403, "無效的請求來源")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func adminID(c *gin.Context) uint64 { return c.GetUint64("adminID") }
func session(c *gin.Context) {
	c.JSON(200, gin.H{"admin": gin.H{"id": adminID(c), "displayName": c.GetString("adminName")}})
}
func logout(c *gin.Context) {
	if token, err := c.Cookie(cookieName); err == nil {
		digest := sha256.Sum256([]byte(token))
		_ = db(c).Exec("UPDATE jra_admin_sessions SET deleted_at=UTC_TIMESTAMP(3) WHERE token_hash=? AND deleted_at IS NULL", hex.EncodeToString(digest[:])).Error
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, "", -1, "/api/v1/admin", "", c.Request.TLS != nil, true)
	c.Status(204)
}

func fail(c *gin.Context, code int, message string) { c.JSON(code, gin.H{"error": message}) }

func auditAction(tx *gorm.DB, adminID uint64, action, target string, targetID uint64, detail string) error {
	return tx.Exec("INSERT INTO jra_admin_audit (admin_id, action, target_type, target_id, detail) VALUES (?,?,?,?,?)", adminID, action, target, targetID, detail).Error
}
