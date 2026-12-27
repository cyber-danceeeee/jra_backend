package client

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"jra/internal/wallet"
)

type walletMovementRow struct {
	ID              uint64    `json:"id"`
	Direction       string    `json:"direction"`
	Reason          string    `json:"reason"`
	AmountYen       uint64    `json:"amountYen"`
	BalanceAfterYen uint64    `json:"balanceAfterYen"`
	CreatedAt       time.Time `json:"createdAt"`
}

func walletBalance(c *gin.Context) {
	balance, err := wallet.Balance(db(c), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "残高を取得できませんでした。"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"balanceYen": balance, "availableYen": balance, "currency": "JPY"})
}

func walletMovements(c *gin.Context) {
	rows := []walletMovementRow{}
	if err := db(c).Raw(`SELECT id, direction, reason, amount_yen, balance_after_yen, created_at
		FROM jra_wallet_transactions WHERE user_id = ? AND deleted_at IS NULL ORDER BY id DESC LIMIT 100`, currentUserID(c)).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "残高履歴を取得できませんでした。"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"movements": rows})
}
