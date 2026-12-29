package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jra/internal/database"
	"jra/internal/wallet"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)
var errIdempotencyConflict = errors.New("request ID already used for another vote")

type regularItem struct {
	Horse string `json:"horse"`
	Units int    `json:"units"`
}
type regularVote struct {
	ClientRequestID   string        `json:"clientRequestId"`
	Items             []regularItem `json:"items"`
	ConfirmedTotalYen int           `json:"confirmedTotalYen"`
}
type regularQuote struct {
	RaceID   uint64        `json:"raceId"`
	BetType  string        `json:"betType"`
	Items    []regularItem `json:"items"`
	TotalYen int           `json:"totalYen"`
}

func db(c *gin.Context) *gorm.DB { return database.GetDB().WithContext(c.Request.Context()) }

func validateRegular(c *gin.Context, request regularVote) (regularQuote, error) {
	if len(request.Items) == 0 || len(request.Items) > 50 {
		return regularQuote{}, errors.New("select 1 to 50 vote items")
	}
	var raceID uint64
	raceName := "有馬記念(GI)"
	if err := db(c).Raw("SELECT id FROM jra_races WHERE name = ? AND status = 'demo' AND deleted_at IS NULL LIMIT 1", raceName).Scan(&raceID).Error; err != nil || raceID == 0 {
		return regularQuote{}, errors.New("demo race unavailable; import database/002_demo_seed.sql")
	}
	var runners []int
	if err := db(c).Raw("SELECT horse_number FROM jra_runners WHERE race_id = ? AND deleted_at IS NULL", raceID).Scan(&runners).Error; err != nil {
		return regularQuote{}, errors.New("runner list unavailable")
	}
	allowed := map[int]bool{}
	for _, number := range runners {
		allowed[number] = true
	}
	seen := map[int]bool{}
	total := 0
	for _, item := range request.Items {
		number, err := strconv.Atoi(item.Horse)
		if err != nil || !allowed[number] || seen[number] {
			return regularQuote{}, errors.New("invalid or duplicate horse")
		}
		if item.Units < 1 || item.Units > 9999 {
			return regularQuote{}, errors.New("amount must be 100 to 999900 yen")
		}
		seen[number] = true
		total += item.Units * 100
	}
	return regularQuote{RaceID: raceID, BetType: "2", Items: request.Items, TotalYen: total}, nil
}

func quoteRegular(c *gin.Context) {
	var request regularVote
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid vote"})
		return
	}
	quote, err := validateRegular(c, request)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	balance, err := wallet.Balance(db(c), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "残高を取得できませんでした。"})
		return
	}
	if balance < uint64(quote.TotalYen) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "購入可能残高が不足しています。"})
		return
	}
	c.JSON(http.StatusOK, quote)
}

func submitRegular(c *gin.Context) { submitBet(c) }
func submitLocal(c *gin.Context)   { submitLocalVote(c) }

func submitBet(c *gin.Context) {
	userID := currentUserID(c)
	var request regularVote
	if err := c.ShouldBindJSON(&request); err != nil || !requestIDPattern.MatchString(request.ClientRequestID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid vote request"})
		return
	}
	quote, err := validateRegular(c, request)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	var receipt string
	var submittedAt time.Time
	err = db(c).Transaction(func(tx *gorm.DB) error {
		var existing struct {
			ID            uint64
			ReceiptNumber string
			TotalYen      int
			SubmittedAt   time.Time
		}
		if err := tx.Raw("SELECT id, receipt_number, total_yen, submitted_at FROM jra_bet_orders WHERE user_id = ? AND client_request_id = ? LIMIT 1", userID, request.ClientRequestID).Scan(&existing).Error; err != nil {
			return err
		}
		if existing.ReceiptNumber != "" {
			var lines []struct {
				CombinationKey string
				StakeYen       int
			}
			if err := tx.Raw("SELECT combination_key, stake_yen FROM jra_bet_order_lines WHERE order_id = ? ORDER BY line_number", existing.ID).Scan(&lines).Error; err != nil {
				return err
			}
			if existing.TotalYen != quote.TotalYen || len(lines) != len(request.Items) {
				return errIdempotencyConflict
			}
			for index, line := range lines {
				if line.CombinationKey != request.Items[index].Horse || line.StakeYen != request.Items[index].Units*100 {
					return errIdempotencyConflict
				}
			}
			receipt = existing.ReceiptNumber
			submittedAt = existing.SubmittedAt
			return nil
		}
		if _, err := wallet.Apply(tx, userID, wallet.Movement{Direction: "debit", Reason: "regular_bet", AmountYen: uint64(quote.TotalYen), ReferenceKey: "bet:" + request.ClientRequestID}); err != nil {
			return err
		}
		now := time.Now().UTC()
		submittedAt = now
		if err := tx.Exec("INSERT INTO jra_bet_orders (user_id, client_request_id, kind, status, source_system, submitted_at, total_yen) VALUES (?, ?, 'regular', 'demo_accepted', 'local_demo', ?, ?)", userID, request.ClientRequestID, now, quote.TotalYen).Error; err != nil {
			return err
		}
		var orderID uint64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&orderID).Error; err != nil || orderID == 0 {
			return errors.New("order creation failed")
		}
		receipt = fmt.Sprintf("LOCAL-%08d", orderID)
		if err := tx.Exec("UPDATE jra_bet_orders SET receipt_number = ? WHERE id = ?", receipt, orderID).Error; err != nil {
			return err
		}
		for index, item := range request.Items {
			selection, _ := json.Marshal(map[string]any{"horses": []int{mustHorseNumber(item.Horse)}})
			if err := tx.Exec("INSERT INTO jra_bet_order_lines (order_id, line_number, race_id, bet_type_code, method_code, selection, combination_key, stake_yen, status) VALUES (?, ?, ?, '2', '0', ?, ?, ?, 'demo_accepted')", orderID, index+1, quote.RaceID, string(selection), item.Horse, item.Units*100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "購入可能残高が不足しています。"})
			return
		}
		if errors.Is(err, errIdempotencyConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save demo vote"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"receiptNumber": receipt, "totalYen": quote.TotalYen, "status": "demo_accepted", "items": request.Items, "submittedAt": submittedAt.UTC().Format(time.RFC3339)})
}

func mustHorseNumber(value string) int { number, _ := strconv.Atoi(value); return number }
