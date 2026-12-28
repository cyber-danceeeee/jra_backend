package client

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
)

var depositRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,80}$`)

func createDeposit(c *gin.Context) {
	var input struct {
		AmountYen       uint64 `json:"amountYen"`
		Channel         string `json:"channel"`
		ClientRequestID string `json:"clientRequestId"`
	}
	if c.ShouldBindJSON(&input) != nil || input.AmountYen < 100 || input.AmountYen > 100000 || input.AmountYen%100 != 0 || input.Channel != "PayPay" || !depositRequestIDPattern.MatchString(input.ClientRequestID) {
		c.JSON(400, gin.H{"error": "入金額または申請内容を確認してください。"})
		return
	}
	userID := currentUserID(c)
	var existing struct {
		ID        uint64
		AmountYen uint64
		Channel   string
		Status    string
	}
	if err := db(c).Raw("SELECT id,amount_yen,channel,status FROM jra_deposit_requests WHERE user_id=? AND client_request_id=? LIMIT 1", userID, input.ClientRequestID).Scan(&existing).Error; err != nil {
		c.JSON(500, gin.H{"error": "入金申請を確認できませんでした。"})
		return
	}
	if existing.ID != 0 && (existing.AmountYen != input.AmountYen || existing.Channel != input.Channel) {
		c.JSON(409, gin.H{"error": "申請番号が別の内容に使用されています。"})
		return
	}
	if existing.ID == 0 {
		result := db(c).Exec("INSERT INTO jra_deposit_requests (user_id,client_request_id,amount_yen,channel,status) VALUES (?,?,?,?,'pending')", userID, input.ClientRequestID, input.AmountYen, input.Channel)
		if result.Error != nil {
			if err := db(c).Raw("SELECT id,amount_yen,channel,status FROM jra_deposit_requests WHERE user_id=? AND client_request_id=? LIMIT 1", userID, input.ClientRequestID).Scan(&existing).Error; err != nil || existing.ID == 0 {
				c.JSON(500, gin.H{"error": "入金申請を保存できませんでした。"})
				return
			}
		}
		if err := db(c).Raw("SELECT id,amount_yen,channel,status FROM jra_deposit_requests WHERE user_id=? AND client_request_id=? LIMIT 1", userID, input.ClientRequestID).Scan(&existing).Error; err != nil {
			c.JSON(500, gin.H{"error": "入金申請を確認できませんでした。"})
			return
		}
	}
	if existing.AmountYen != input.AmountYen || existing.Channel != input.Channel {
		c.JSON(409, gin.H{"error": "申請番号が別の内容に使用されています。"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": existing.ID, "status": existing.Status, "amountYen": existing.AmountYen})
}

func clientDeposits(c *gin.Context) {
	page, err1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, err2 := strconv.Atoi(c.DefaultQuery("pagesize", "20"))
	if err1 != nil || err2 != nil || page < 1 || size < 1 || size > 100 {
		c.JSON(400, gin.H{"error": "invalid pagination"})
		return
	}
	var total uint64
	if err := db(c).Raw("SELECT COUNT(*) FROM jra_deposit_requests WHERE user_id=? AND deleted_at IS NULL", currentUserID(c)).Scan(&total).Error; err != nil {
		c.JSON(500, gin.H{"error": "入金履歴を取得できませんでした。"})
		return
	}
	type row struct {
		ID        uint64 `json:"id"`
		AmountYen uint64 `json:"amountYen"`
		Channel   string `json:"channel"`
		Status    string `json:"status"`
		CreatedAt string `json:"createdAt"`
	}
	rows := []row{}
	if err := db(c).Raw("SELECT id,amount_yen,channel,status,CAST(created_at AS CHAR) created_at FROM jra_deposit_requests WHERE user_id=? AND deleted_at IS NULL ORDER BY id DESC LIMIT ? OFFSET ?", currentUserID(c), size, (page-1)*size).Scan(&rows).Error; err != nil {
		c.JSON(500, gin.H{"error": "入金履歴を取得できませんでした。"})
		return
	}
	c.JSON(200, gin.H{"items": rows, "total": total, "page": page, "pagesize": size})
}
