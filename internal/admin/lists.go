package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"jra/internal/maintenance"
)

type pageRequest struct{ Page, PageSize, Offset int }

func pagination(c *gin.Context) (pageRequest, bool) {
	page, err1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, err2 := strconv.Atoi(c.DefaultQuery("pagesize", "20"))
	if err1 != nil || err2 != nil || page < 1 || size < 1 || size > 100 || page > 100000 {
		fail(c, 400, "page 或 pagesize 無效")
		return pageRequest{}, false
	}
	return pageRequest{page, size, (page - 1) * size}, true
}

func idParam(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fail(c, 400, "無效的編號")
		return 0, false
	}
	return id, true
}

func listRows(c *gin.Context, countSQL, rowsSQL string, args []any, dest any) {
	p, ok := pagination(c)
	if !ok {
		return
	}
	var total int64
	if err := db(c).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		fail(c, 500, "無法讀取列表")
		return
	}
	if err := db(c).Raw(rowsSQL, append(append([]any{}, args...), p.PageSize, p.Offset)...).Scan(dest).Error; err != nil {
		fail(c, 500, "無法讀取列表")
		return
	}
	c.JSON(200, gin.H{"items": dest, "total": total, "page": p.Page, "pagesize": p.PageSize})
}

type userRow struct {
	ID           uint64    `json:"id"`
	DisplayName  string    `json:"displayName"`
	MemberNumber string    `json:"memberNumber"`
	PINSet       bool      `json:"pinSet" gorm:"column:pin_set"`
	PARSSet      bool      `json:"parsSet" gorm:"column:pars_set"`
	BalanceYen   uint64    `json:"balanceYen"`
	CreatedAt    time.Time `json:"createdAt"`
}

const userFrom = ` FROM jra_users u LEFT JOIN jra_login_credentials lc ON lc.user_id=u.id AND lc.deleted_at IS NULL
 LEFT JOIN jra_wallets w ON w.user_id=u.id AND w.deleted_at IS NULL WHERE u.deleted_at IS NULL`
const userSelect = `SELECT u.id, u.display_name, COALESCE(lc.member_number,'') member_number, (COALESCE(lc.pin_hash,'') <> '') pin_set, (COALESCE(lc.pars_hash,'') <> '') pars_set, COALESCE(w.balance_yen,0) balance_yen, u.created_at`

func users(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	where := userFrom
	args := []any{}
	if q != "" {
		where += " AND lc.member_number LIKE ?"
		pattern := "%" + q + "%"
		args = []any{pattern}
	}
	rows := []userRow{}
	listRows(c, "SELECT COUNT(*)"+where, userSelect+where+" ORDER BY u.id DESC LIMIT ? OFFSET ?", args, &rows)
}

func userDetail(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var row userRow
	if err := db(c).Raw(userSelect+userFrom+" AND u.id=? LIMIT 1", id).Scan(&row).Error; err != nil {
		fail(c, 500, "無法讀取用戶")
		return
	}
	if row.ID == 0 {
		fail(c, 404, "找不到用戶")
		return
	}
	c.JSON(200, row)
}

type movementRow struct {
	ID              uint64    `json:"id"`
	UserID          uint64    `json:"userId"`
	DisplayName     string    `json:"displayName"`
	MemberNumber    string    `json:"memberNumber"`
	Direction       string    `json:"direction"`
	Reason          string    `json:"reason"`
	AmountYen       uint64    `json:"amountYen"`
	BalanceAfterYen uint64    `json:"balanceAfterYen"`
	ReferenceKey    string    `json:"referenceKey"`
	CreatedAt       time.Time `json:"createdAt"`
}

const movementFrom = ` FROM jra_wallet_transactions t JOIN jra_users u ON u.id=t.user_id LEFT JOIN jra_login_credentials lc ON lc.user_id=u.id AND lc.deleted_at IS NULL WHERE t.deleted_at IS NULL`
const movementSelect = `SELECT t.id,t.user_id,u.display_name,COALESCE(lc.member_number,'') member_number,t.direction,t.reason,t.amount_yen,t.balance_after_yen,t.reference_key,t.created_at`

func movementsFor(c *gin.Context, userID uint64) {
	where := movementFrom
	args := []any{}
	if userID != 0 {
		where += " AND t.user_id=?"
		args = append(args, userID)
	}
	rows := []movementRow{}
	listRows(c, "SELECT COUNT(*)"+where, movementSelect+where+" ORDER BY t.id DESC LIMIT ? OFFSET ?", args, &rows)
}
func movements(c *gin.Context) {
	value := c.Query("memberNumber")
	if value == "" {
		movementsFor(c, 0)
		return
	}
	if !memberNumberPattern.MatchString(value) {
		fail(c, 400, "無效的會員號")
		return
	}
	var id uint64
	if err := db(c).Raw("SELECT user_id FROM jra_login_credentials WHERE member_number=? AND deleted_at IS NULL", value).Scan(&id).Error; err != nil {
		fail(c, 500, "無法讀取會員")
		return
	}
	if id == 0 {
		fail(c, 404, "找不到會員")
		return
	}
	movementsFor(c, id)
}
func userMovements(c *gin.Context) {
	id, ok := idParam(c)
	if ok {
		movementsFor(c, id)
	}
}

type betRow struct {
	ID             uint64     `json:"id"`
	ReceiptNumber  string     `json:"receiptNumber"`
	UserID         uint64     `json:"userId"`
	DisplayName    string     `json:"displayName"`
	MemberNumber   string     `json:"memberNumber"`
	RaceID         uint64     `json:"raceId"`
	RaceDate       string     `json:"raceDate"`
	Venue          string     `json:"venue"`
	RaceNumber     uint8      `json:"raceNumber"`
	RaceName       string     `json:"raceName"`
	BetTypeCode    string     `json:"betTypeCode"`
	CombinationKey string     `json:"combinationKey"`
	StakeYen       uint64     `json:"stakeYen"`
	Status         string     `json:"status"`
	ResultStatus   string     `json:"resultStatus"`
	PayoutYen      uint64     `json:"payoutYen"`
	SubmittedAt    *time.Time `json:"submittedAt"`
}

const betFrom = ` FROM jra_bet_order_lines l JOIN jra_bet_orders o ON o.id=l.order_id
 JOIN jra_users u ON u.id=o.user_id LEFT JOIN jra_login_credentials lc ON lc.user_id=u.id AND lc.deleted_at IS NULL LEFT JOIN jra_races r ON r.id=l.race_id
 LEFT JOIN jra_meetings m ON m.id=r.meeting_id LEFT JOIN jra_race_days d ON d.id=m.race_day_id
 LEFT JOIN jra_venues v ON v.id=m.venue_id LEFT JOIN jra_bet_settlements s ON s.order_line_id=l.id AND s.deleted_at IS NULL
 WHERE l.deleted_at IS NULL AND o.deleted_at IS NULL`
const betSelect = `SELECT l.id,o.receipt_number,o.user_id,u.display_name,COALESCE(lc.member_number,'') member_number,COALESCE(l.race_id,0) race_id,
 COALESCE(CAST(d.race_date AS CHAR),'') race_date,COALESCE(v.name,'') venue,COALESCE(r.race_number,0) race_number,
 COALESCE(r.name,'') race_name,COALESCE(l.bet_type_code,'') bet_type_code,l.combination_key,l.stake_yen,
 l.status,COALESCE(s.result_status,'') result_status,COALESCE(s.payout_yen,0) payout_yen,o.submitted_at`

func betsFor(c *gin.Context, userID uint64) {
	where := betFrom
	args := []any{}
	if userID != 0 {
		where += " AND o.user_id=?"
		args = append(args, userID)
	}
	if date := c.Query("date"); date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			fail(c, 400, "日期格式無效")
			return
		}
		where += " AND d.race_date=?"
		args = append(args, date)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		where += " AND (o.receipt_number LIKE ? OR lc.member_number LIKE ? OR v.name LIKE ?)"
		pattern := "%" + q + "%"
		args = append(args, pattern, pattern, pattern)
	}
	if status := c.Query("status"); status != "" {
		where += " AND l.status=?"
		args = append(args, status)
	}
	rows := []betRow{}
	listRows(c, "SELECT COUNT(*)"+where, betSelect+where+" ORDER BY l.id DESC LIMIT ? OFFSET ?", args, &rows)
}
func bets(c *gin.Context) { betsFor(c, 0) }
func userBets(c *gin.Context) {
	id, ok := idParam(c)
	if ok {
		betsFor(c, id)
	}
}

type raceRow struct {
	ID           uint64 `json:"id"`
	RaceDate     string `json:"raceDate"`
	Venue        string `json:"venue"`
	RaceNumber   uint8  `json:"raceNumber"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	ResultStatus string `json:"resultStatus"`
	SourceRef    string `json:"sourceRef"`
	PayoutRules  string `json:"payoutRules"`
	PendingBets  uint64 `json:"pendingBets"`
}

func races(c *gin.Context) {
	from := ` FROM jra_races r JOIN jra_meetings m ON m.id=r.meeting_id JOIN jra_race_days d ON d.id=m.race_day_id
 JOIN jra_venues v ON v.id=m.venue_id LEFT JOIN jra_race_results rr ON rr.race_id=r.id AND rr.deleted_at IS NULL WHERE r.deleted_at IS NULL`
	rows := []raceRow{}
	listRows(c, "SELECT COUNT(*)"+from, `SELECT r.id,CAST(d.race_date AS CHAR) race_date,v.name venue,r.race_number,r.name,r.status,
 COALESCE(rr.status,'') result_status,COALESCE(rr.source_ref,'') source_ref,COALESCE(CAST(rr.payout_rules AS CHAR),'[]') payout_rules,
 (SELECT COUNT(*) FROM jra_bet_order_lines l WHERE l.race_id=r.id AND l.deleted_at IS NULL AND NOT EXISTS
 (SELECT 1 FROM jra_bet_settlements s WHERE s.order_line_id=l.id AND s.deleted_at IS NULL AND s.result_status<>'pending')) pending_bets`+from+" ORDER BY d.race_date DESC,r.race_number DESC LIMIT ? OFFSET ?", nil, &rows)
}

func settings(c *gin.Context) {
	var row struct {
		MaintenanceEnabled    bool   `json:"maintenanceEnabled"`
		MaintenanceNoticeHTML string `json:"maintenanceNoticeHtml" gorm:"column:maintenance_notice_html"`
		CentralEnabled        bool   `json:"centralEnabled"`
		LocalEnabled          bool   `json:"localEnabled"`
	}
	if err := db(c).Raw("SELECT s.maintenance_enabled, COALESCE(s.maintenance_notice_html, '') AS maintenance_notice_html, r.central_enabled, r.local_enabled FROM jra_site_settings s JOIN jra_racing_channels r ON r.id=1 AND r.deleted_at IS NULL WHERE s.id=1 AND s.deleted_at IS NULL").Scan(&row).Error; err != nil {
		fail(c, 500, "無法讀取設定")
		return
	}
	row.MaintenanceNoticeHTML = maintenance.SanitizeNotice(row.MaintenanceNoticeHTML)
	c.JSON(200, row)
}

func audit(c *gin.Context) {
	type row struct {
		ID         uint64    `json:"id"`
		AdminName  string    `json:"adminName"`
		Action     string    `json:"action"`
		TargetType string    `json:"targetType"`
		TargetID   uint64    `json:"targetId"`
		Detail     string    `json:"detail"`
		CreatedAt  time.Time `json:"createdAt"`
	}
	from := ` FROM jra_admin_audit a JOIN jra_admin_users u ON u.id=a.admin_id WHERE a.deleted_at IS NULL`
	rows := []row{}
	listRows(c, "SELECT COUNT(*)"+from, `SELECT a.id,u.display_name admin_name,a.action,a.target_type,a.target_id,COALESCE(CAST(a.detail AS CHAR),'{}') detail,a.created_at`+from+" ORDER BY a.id DESC LIMIT ? OFFSET ?", nil, &rows)
}

func overview(c *gin.Context) {
	queries := []struct{ key, sql string }{
		{"users", "SELECT COUNT(*) FROM jra_users WHERE deleted_at IS NULL"},
		{"pendingDeposits", "SELECT COUNT(*) FROM jra_deposit_requests WHERE deleted_at IS NULL AND status='pending'"},
		{"pendingBets", "SELECT COUNT(*) FROM jra_bet_order_lines l WHERE l.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM jra_bet_settlements s WHERE s.order_line_id=l.id AND s.deleted_at IS NULL AND s.result_status<>'pending')"},
		{"unsettledRaces", "SELECT COUNT(*) FROM jra_races r WHERE r.deleted_at IS NULL AND EXISTS (SELECT 1 FROM jra_bet_order_lines l WHERE l.race_id=r.id AND l.deleted_at IS NULL) AND NOT EXISTS (SELECT 1 FROM jra_race_results x WHERE x.race_id=r.id AND x.status='settled' AND x.deleted_at IS NULL)"},
		{"totalBalanceYen", "SELECT COALESCE(SUM(balance_yen),0) FROM jra_wallets WHERE deleted_at IS NULL"},
	}
	result := gin.H{}
	for _, q := range queries {
		var n uint64
		if err := db(c).Raw(q.sql).Scan(&n).Error; err != nil {
			fail(c, http.StatusInternalServerError, "無法讀取總覽")
			return
		}
		result[q.key] = n
	}
	c.JSON(200, result)
}
