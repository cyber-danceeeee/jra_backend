package admin

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"jra/internal/maintenance"
	"jra/internal/wallet"
)

var memberNumberPattern = regexp.MustCompile(`^[0-9]{8}$`)
var pinPattern = regexp.MustCompile(`^[0-9]{4}$`)

func createUser(c *gin.Context) {
	var input struct {
		MemberNumber string `json:"memberNumber"`
		PIN          string `json:"pin"`
		PARS         string `json:"pars"`
	}
	if c.ShouldBindJSON(&input) != nil || !memberNumberPattern.MatchString(input.MemberNumber) || !pinPattern.MatchString(input.PIN) || !pinPattern.MatchString(input.PARS) {
		fail(c, 400, "請填寫 8 位會員號及兩組 4 位數密碼")
		return
	}
	pinHash, err := bcrypt.GenerateFromPassword([]byte(input.PIN), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "無法新增用戶")
		return
	}
	parsHash, err := bcrypt.GenerateFromPassword([]byte(input.PARS), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "無法新增用戶")
		return
	}
	var id uint64
	err = db(c).Transaction(func(tx *gorm.DB) error {
		// The legacy schema requires display_name; member number is the internal placeholder.
		// Customer authentication only uses member_number, PIN and P-ARS.
		if err := tx.Exec("INSERT INTO jra_users (display_name) VALUES (?)", input.MemberNumber).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
			return err
		}
		if err := tx.Exec("INSERT INTO jra_login_credentials (user_id,member_number,pin_hash,pars_hash) VALUES (?,?,?,?)", id, input.MemberNumber, string(pinHash), string(parsHash)).Error; err != nil {
			return err
		}
		if err := tx.Exec("INSERT INTO jra_wallets (user_id,balance_yen) VALUES (?,0)", id).Error; err != nil {
			return err
		}
		return auditAction(tx, adminID(c), "user.create", "user", id, `{}`)
	})
	if err != nil {
		fail(c, 409, "無法新增用戶；會員號可能已存在")
		return
	}
	c.JSON(201, gin.H{"id": id})
}

func updateUser(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input struct {
		MemberNumber string `json:"memberNumber"`
	}
	if c.ShouldBindJSON(&input) != nil || !memberNumberPattern.MatchString(input.MemberNumber) {
		fail(c, 400, "8 位會員號無效")
		return
	}
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var exists uint64
		if err := tx.Raw("SELECT id FROM jra_users WHERE id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&exists).Error; err != nil {
			return err
		}
		if exists == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec("UPDATE jra_login_credentials SET member_number=? WHERE user_id=? AND deleted_at IS NULL", input.MemberNumber, id).Error; err != nil {
			return err
		}
		return auditAction(tx, adminID(c), "user.update", "user", id, `{}`)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到用戶")
		return
	}
	if err != nil {
		fail(c, 409, "無法更新用戶；會員號可能已存在")
		return
	}
	c.JSON(200, gin.H{"id": id})
}

func resetUserCredentials(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input struct {
		Field string `json:"field"`
	}
	if c.ShouldBindJSON(&input) != nil || (input.Field != "pin" && input.Field != "pars") {
		fail(c, 400, "請選擇暗証番号或 P-ARS 番号")
		return
	}
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		fail(c, 500, "無法產生新號碼")
		return
	}
	code := fmt.Sprintf("%04d", binary.BigEndian.Uint32(bytes)%10000)
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "無法重置號碼")
		return
	}
	column := "pin_hash"
	if input.Field == "pars" {
		column = "pars_hash"
	}
	err = db(c).Transaction(func(tx *gorm.DB) error {
		var credentialID uint64
		if err := tx.Raw("SELECT id FROM jra_login_credentials WHERE user_id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&credentialID).Error; err != nil {
			return err
		}
		if credentialID == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec("UPDATE jra_login_credentials SET "+column+"=? WHERE id=?", string(hash), credentialID).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE jra_sessions SET deleted_at=UTC_TIMESTAMP(3) WHERE user_id=? AND deleted_at IS NULL", id).Error; err != nil {
			return err
		}
		detail, _ := json.Marshal(gin.H{"field": input.Field})
		return auditAction(tx, adminID(c), "user.credentials.reset", "user", id, string(detail))
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到用戶")
		return
	}
	if err != nil {
		fail(c, 409, "無法重置號碼")
		return
	}
	c.JSON(200, gin.H{"field": input.Field, "newNumber": code})
}

func deleteUser(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var balance uint64
		if err := tx.Raw("SELECT balance_yen FROM jra_wallets WHERE user_id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&balance).Error; err != nil {
			return err
		}
		if balance != 0 {
			return errors.New("用戶餘額必須為零才能刪除")
		}
		var unsettled uint64
		if err := tx.Raw(`SELECT COUNT(*) FROM jra_bet_orders o JOIN jra_bet_order_lines l ON l.order_id=o.id
   LEFT JOIN jra_bet_settlements s ON s.order_line_id=l.id AND s.deleted_at IS NULL
   WHERE o.user_id=? AND o.deleted_at IS NULL AND l.deleted_at IS NULL AND (s.id IS NULL OR s.result_status='pending')`, id).Scan(&unsettled).Error; err != nil {
			return err
		}
		if unsettled != 0 {
			return errors.New("用戶仍有未結算注單")
		}
		var pendingDeposits uint64
		if err := tx.Raw("SELECT COUNT(*) FROM jra_deposit_requests WHERE user_id=? AND status='pending' AND deleted_at IS NULL", id).Scan(&pendingDeposits).Error; err != nil {
			return err
		}
		if pendingDeposits != 0 {
			return errors.New("用戶仍有待審核入金")
		}
		result := tx.Exec("UPDATE jra_users SET deleted_at=UTC_TIMESTAMP(3) WHERE id=? AND deleted_at IS NULL", id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec("UPDATE jra_login_credentials SET deleted_at=UTC_TIMESTAMP(3) WHERE user_id=? AND deleted_at IS NULL", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE jra_sessions SET deleted_at=UTC_TIMESTAMP(3) WHERE user_id=? AND deleted_at IS NULL", id).Error; err != nil {
			return err
		}
		return auditAction(tx, adminID(c), "user.delete", "user", id, `{}`)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到用戶")
		return
	}
	if err != nil {
		fail(c, 409, err.Error())
		return
	}
	c.Status(204)
}

func adjustWallet(c *gin.Context) {
	var input struct {
		MemberNumber string `json:"memberNumber"`
		Direction    string `json:"direction"`
		AmountYen    uint64 `json:"amountYen"`
		Note         string `json:"note"`
		RequestID    string `json:"requestId"`
	}
	if c.ShouldBindJSON(&input) != nil || !memberNumberPattern.MatchString(input.MemberNumber) || (input.Direction != "credit" && input.Direction != "debit") || input.AmountYen == 0 || input.AmountYen > 1_000_000_000 || len(strings.TrimSpace(input.Note)) < 2 || len(input.RequestID) < 8 || len(input.RequestID) > 70 {
		fail(c, 400, "資金調整資料無效")
		return
	}
	var balance uint64
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var userID uint64
		if err := tx.Raw("SELECT lc.user_id FROM jra_login_credentials lc JOIN jra_users u ON u.id=lc.user_id WHERE lc.member_number=? AND lc.deleted_at IS NULL AND u.deleted_at IS NULL", input.MemberNumber).Scan(&userID).Error; err != nil {
			return err
		}
		if userID == 0 {
			return gorm.ErrRecordNotFound
		}
		var err error
		balance, err = wallet.Apply(tx, userID, wallet.Movement{Direction: input.Direction, Reason: "admin_adjustment", AmountYen: input.AmountYen, ReferenceKey: "admin:" + input.RequestID})
		if err != nil {
			return err
		}
		detail, _ := json.Marshal(gin.H{"note": strings.TrimSpace(input.Note), "direction": input.Direction, "amountYen": input.AmountYen, "requestId": input.RequestID})
		return auditAction(tx, adminID(c), "wallet.adjust", "user", userID, string(detail))
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到用戶")
		return
	}
	if errors.Is(err, wallet.ErrInsufficientFunds) {
		fail(c, 422, "餘額不足")
		return
	}
	if err != nil {
		fail(c, 409, "無法調整餘額")
		return
	}
	c.JSON(200, gin.H{"balanceYen": balance})
}

type depositRow struct {
	ID           uint64     `json:"id"`
	UserID       uint64     `json:"userId"`
	DisplayName  string     `json:"displayName"`
	MemberNumber string     `json:"memberNumber"`
	AmountYen    uint64     `json:"amountYen"`
	Channel      string     `json:"channel"`
	PaymentRef   string     `json:"paymentRef"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	ReviewedAt   *time.Time `json:"reviewedAt"`
}

func deposits(c *gin.Context) {
	from := ` FROM jra_deposit_requests d JOIN jra_users u ON u.id=d.user_id LEFT JOIN jra_login_credentials lc ON lc.user_id=u.id AND lc.deleted_at IS NULL WHERE d.deleted_at IS NULL`
	args := []any{}
	if status := c.Query("status"); status != "" {
		if status != "pending" && status != "approved" && status != "rejected" {
			fail(c, 400, "無效的狀態")
			return
		}
		from += " AND d.status=?"
		args = append(args, status)
	}
	rows := []depositRow{}
	listRows(c, "SELECT COUNT(*)"+from, `SELECT d.id,d.user_id,u.display_name,COALESCE(lc.member_number,'') member_number,d.amount_yen,d.channel,COALESCE(d.payment_ref,'') payment_ref,d.status,d.created_at,d.reviewed_at`+from+" ORDER BY d.id DESC LIMIT ? OFFSET ?", args, &rows)
}
func approveDeposit(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input struct {
		PaymentRef string `json:"paymentRef"`
	}
	if c.ShouldBindJSON(&input) != nil || len(strings.TrimSpace(input.PaymentRef)) < 4 || len(input.PaymentRef) > 128 {
		fail(c, 400, "請填寫已核實的交易憑證")
		return
	}
	var balance uint64
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var row struct {
			UserID    uint64
			AmountYen uint64
			Status    string
		}
		if err := tx.Raw("SELECT user_id,amount_yen,status FROM jra_deposit_requests WHERE id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&row).Error; err != nil {
			return err
		}
		if row.UserID == 0 {
			return gorm.ErrRecordNotFound
		}
		if row.Status != "pending" {
			return errors.New("申請已處理")
		}
		if err := tx.Exec("UPDATE jra_deposit_requests SET status='approved',payment_ref=?,reviewed_by=?,reviewed_at=UTC_TIMESTAMP(3) WHERE id=?", strings.TrimSpace(input.PaymentRef), adminID(c), id).Error; err != nil {
			return err
		}
		var err error
		balance, err = wallet.Apply(tx, row.UserID, wallet.Movement{Direction: "credit", Reason: "deposit_approved", AmountYen: row.AmountYen, ReferenceKey: fmt.Sprintf("deposit:%d", id)})
		if err != nil {
			return err
		}
		return auditAction(tx, adminID(c), "deposit.approve", "deposit", id, `{}`)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到申請")
		return
	}
	if err != nil {
		fail(c, 409, "無法審核入金；請檢查交易憑證是否重複")
		return
	}
	c.JSON(200, gin.H{"balanceYen": balance})
}
func rejectDeposit(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	err := db(c).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec("UPDATE jra_deposit_requests SET status='rejected',reviewed_by=?,reviewed_at=UTC_TIMESTAMP(3) WHERE id=? AND status='pending' AND deleted_at IS NULL", adminID(c), id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return auditAction(tx, adminID(c), "deposit.reject", "deposit", id, `{}`)
	})
	if err != nil {
		fail(c, 409, "申請不存在或已處理")
		return
	}
	c.JSON(200, gin.H{"id": id})
}

var errInvalidRacingChannels = errors.New("exactly one racing channel must remain enabled")

func selectRacingChannel(central, local bool, requestedCentral, requestedLocal *bool) (bool, bool, error) {
	if requestedCentral != nil && requestedLocal != nil {
		if *requestedCentral == *requestedLocal {
			return false, false, errInvalidRacingChannels
		}
		return *requestedCentral, *requestedLocal, nil
	}
	if requestedCentral != nil {
		if *requestedCentral {
			return true, false, nil
		}
		if local {
			return false, true, nil
		}
		return false, false, errInvalidRacingChannels
	}
	if requestedLocal != nil {
		if *requestedLocal {
			return false, true, nil
		}
		if central {
			return true, false, nil
		}
		return false, false, errInvalidRacingChannels
	}
	if central == local {
		return false, false, errInvalidRacingChannels
	}
	return central, local, nil
}

func updateSettings(c *gin.Context) {
	var input struct {
		MaintenanceEnabled    *bool   `json:"maintenanceEnabled"`
		MaintenanceNoticeHTML *string `json:"maintenanceNoticeHtml"`
		CentralEnabled        *bool   `json:"centralEnabled"`
		LocalEnabled          *bool   `json:"localEnabled"`
	}
	if c.ShouldBindJSON(&input) != nil || (input.MaintenanceEnabled == nil && input.MaintenanceNoticeHTML == nil && input.CentralEnabled == nil && input.LocalEnabled == nil) {
		fail(c, 400, "設定資料無效")
		return
	}
	if input.MaintenanceNoticeHTML != nil {
		if len(*input.MaintenanceNoticeHTML) > maintenance.MaxNoticeBytes {
			fail(c, 400, "維護公告內容過長")
			return
		}
		clean := maintenance.SanitizeNotice(*input.MaintenanceNoticeHTML)
		input.MaintenanceNoticeHTML = &clean
	}
	var updated struct {
		MaintenanceEnabled    bool   `json:"maintenanceEnabled"`
		MaintenanceNoticeHTML string `json:"maintenanceNoticeHtml" gorm:"column:maintenance_notice_html"`
		CentralEnabled        bool   `json:"centralEnabled"`
		LocalEnabled          bool   `json:"localEnabled"`
	}
	err := db(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw("SELECT s.maintenance_enabled, COALESCE(s.maintenance_notice_html, '') AS maintenance_notice_html, r.central_enabled, r.local_enabled FROM jra_site_settings s JOIN jra_racing_channels r ON r.id=1 AND r.deleted_at IS NULL WHERE s.id=1 AND s.deleted_at IS NULL FOR UPDATE").Scan(&updated).Error; err != nil {
			return err
		}
		if input.MaintenanceEnabled != nil {
			updated.MaintenanceEnabled = *input.MaintenanceEnabled
		}
		if input.MaintenanceNoticeHTML != nil {
			updated.MaintenanceNoticeHTML = *input.MaintenanceNoticeHTML
		}
		central, local, err := selectRacingChannel(updated.CentralEnabled, updated.LocalEnabled, input.CentralEnabled, input.LocalEnabled)
		if err != nil {
			return err
		}
		updated.CentralEnabled, updated.LocalEnabled = central, local
		if err := tx.Exec("UPDATE jra_site_settings SET maintenance_enabled=?, maintenance_notice_html=? WHERE id=1 AND deleted_at IS NULL", updated.MaintenanceEnabled, updated.MaintenanceNoticeHTML).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE jra_racing_channels SET central_enabled=?, local_enabled=? WHERE id=1 AND deleted_at IS NULL", updated.CentralEnabled, updated.LocalEnabled).Error; err != nil {
			return err
		}
		detail, _ := json.Marshal(input)
		return auditAction(tx, adminID(c), "settings.update", "site", 1, string(detail))
	})
	if err != nil {
		if errors.Is(err, errInvalidRacingChannels) {
			fail(c, 400, "中央競馬與地方競馬必須擇一開啟")
		} else {
			fail(c, http.StatusInternalServerError, "無法儲存設定")
		}
		return
	}
	c.JSON(200, updated)
}
