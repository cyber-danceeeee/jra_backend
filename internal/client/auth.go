package client

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "jra_local_session"
const sessionLifetime = 12 * time.Hour

var memberPattern = regexp.MustCompile(`^[0-9]{8}$`)
var secretPattern = regexp.MustCompile(`^[0-9]{4}$`)

type loginRequest struct {
	MemberNumber string `json:"memberNumber"`
	PIN          string `json:"pin"`
	PARS         string `json:"pars"`
}

func login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil || !memberPattern.MatchString(request.MemberNumber) || !secretPattern.MatchString(request.PIN) || !secretPattern.MatchString(request.PARS) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "加入者番号・暗証番号・P-ARS番号を確認してください。"})
		return
	}
	var account struct {
		ID          uint64
		DisplayName string
		PinHash     string
		ParsHash    string
	}
	if err := db(c).Raw(`SELECT u.id, u.display_name, lc.pin_hash, lc.pars_hash
		FROM jra_login_credentials lc JOIN jra_users u ON u.id=lc.user_id
		WHERE lc.member_number=? AND lc.deleted_at IS NULL AND u.deleted_at IS NULL LIMIT 1`, request.MemberNumber).Scan(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ログインを確認できませんでした。"})
		return
	}
	if account.ID == 0 || bcrypt.CompareHashAndPassword([]byte(account.PinHash), []byte(request.PIN)) != nil || bcrypt.CompareHashAndPassword([]byte(account.ParsHash), []byte(request.PARS)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "加入者番号・暗証番号・P-ARS番号が一致しません。"})
		return
	}
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ログインを確認できませんでした。"})
		return
	}
	token := hex.EncodeToString(bytes)
	digest := sha256.Sum256([]byte(token))
	expires := time.Now().UTC().Add(sessionLifetime)
	if err := db(c).Exec("INSERT INTO jra_sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)", account.ID, hex.EncodeToString(digest[:]), expires).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ログインを確認できませんでした。"})
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, token, int(sessionLifetime.Seconds()), "/", "", c.Request.TLS != nil, true)
	c.JSON(http.StatusOK, gin.H{"user": gin.H{"id": account.ID, "displayName": account.DisplayName}, "expiresAt": expires.Format(time.RFC3339)})
}

func RequireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookie)
		if err != nil || len(token) != 64 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "ログインしてください。"})
			return
		}
		digest := sha256.Sum256([]byte(token))
		var account struct {
			ID          uint64
			DisplayName string
		}
		if err := db(c).Raw(`SELECT u.id, u.display_name FROM jra_sessions s
			JOIN jra_users u ON u.id=s.user_id
			WHERE s.token_hash=? AND s.deleted_at IS NULL AND s.expires_at > ? AND u.deleted_at IS NULL LIMIT 1`, hex.EncodeToString(digest[:]), time.Now().UTC()).Scan(&account).Error; err != nil || account.ID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "ログインしてください。"})
			return
		}
		c.Set("userID", account.ID)
		c.Set("displayName", account.DisplayName)
		c.Next()
	}
}

func currentUserID(c *gin.Context) uint64 { return c.GetUint64("userID") }

func session(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": gin.H{"id": currentUserID(c), "displayName": c.GetString("displayName")}})
}

func logout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil {
		digest := sha256.Sum256([]byte(token))
		_ = db(c).Exec("UPDATE jra_sessions SET deleted_at=UTC_TIMESTAMP(3) WHERE token_hash=? AND deleted_at IS NULL", hex.EncodeToString(digest[:])).Error
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, "", -1, "/", "", c.Request.TLS != nil, true)
	c.Status(http.StatusNoContent)
}
