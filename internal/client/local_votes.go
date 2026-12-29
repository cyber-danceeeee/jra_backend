package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"jra/internal/wallet"
)

type localVoteItem struct {
	VenueCode   string `json:"venueCode"`
	RaceNumber  int    `json:"raceNumber"`
	BetTypeCode string `json:"betTypeCode"`
	MethodCode  string `json:"methodCode"`
	Horses      []int  `json:"horses"`
	Units       int    `json:"units"`
}
type localVoteRequest struct {
	ClientRequestID   string          `json:"clientRequestId"`
	ConfirmedTotalYen int             `json:"confirmedTotalYen"`
	Items             []localVoteItem `json:"items"`
}
type checkedLocalItem struct {
	localVoteItem
	RaceID         uint64
	CombinationKey string
}

func localSelectionCount(code string) int {
	switch code {
	case "1", "2":
		return 1
	case "3", "4", "5", "6":
		return 2
	case "7", "8":
		return 3
	default:
		return 0
	}
}

func validateLocalVote(c *gin.Context, request localVoteRequest) ([]checkedLocalItem, int, error) {
	if len(request.Items) == 0 || len(request.Items) > 50 {
		return nil, 0, errors.New("投票内容がありません。")
	}
	checked := make([]checkedLocalItem, 0, len(request.Items))
	total := 0
	seen := map[string]bool{}
	for _, item := range request.Items {
		count := localSelectionCount(item.BetTypeCode)
		if count == 0 || len(item.Horses) != count || item.Units < 1 || item.Units > 9999 {
			return nil, 0, errors.New("投票内容を確認してください。")
		}
		if item.VenueCode != "KOCHI" && item.VenueCode != "OI" {
			return nil, 0, errors.New("競馬場を確認してください。")
		}
		if (item.VenueCode == "KOCHI" && item.RaceNumber != 7) || (item.VenueCode == "OI" && item.RaceNumber != 12) {
			return nil, 0, errors.New("レースを確認してください。")
		}
		var race struct{ ID uint64 }
		if err := db(c).Raw(`SELECT r.id FROM jra_races r JOIN jra_meetings m ON m.id=r.meeting_id JOIN jra_venues v ON v.id=m.venue_id JOIN jra_race_days d ON d.id=m.race_day_id WHERE v.code=? AND r.race_number=? AND d.race_date='2026-12-29' AND r.status='demo' AND r.deleted_at IS NULL LIMIT 1`, item.VenueCode, item.RaceNumber).Scan(&race).Error; err != nil || race.ID == 0 {
			return nil, 0, errors.New("レースを確認してください。")
		}
		var sale struct{ ID uint64 }
		if err := db(c).Raw("SELECT id FROM jra_race_bet_types WHERE race_id=? AND bet_type_code=? AND sale_status='demo' AND deleted_at IS NULL LIMIT 1", race.ID, item.BetTypeCode).Scan(&sale).Error; err != nil || sale.ID == 0 {
			return nil, 0, errors.New("式別を確認してください。")
		}
		var runners []struct {
			HorseNumber int
			FrameNumber int
		}
		if err := db(c).Raw("SELECT horse_number, frame_number FROM jra_runners WHERE race_id=? AND deleted_at IS NULL", race.ID).Scan(&runners).Error; err != nil {
			return nil, 0, err
		}
		allowed := map[int]bool{}
		for _, runner := range runners {
			if item.BetTypeCode == "3" {
				allowed[runner.FrameNumber] = true
			} else {
				allowed[runner.HorseNumber] = true
			}
		}
		numbers := append([]int(nil), item.Horses...)
		if item.BetTypeCode != "6" && item.BetTypeCode != "8" {
			sort.Ints(numbers)
		}
		selected := map[int]bool{}
		for _, number := range numbers {
			if !allowed[number] || selected[number] {
				return nil, 0, errors.New("馬番を確認してください。")
			}
			selected[number] = true
		}
		parts := make([]string, len(numbers))
		for i, number := range numbers {
			parts[i] = strconv.Itoa(number)
		}
		key := strings.Join(parts, "-")
		lineKey := fmt.Sprintf("%d:%s:%s", race.ID, item.BetTypeCode, key)
		if seen[lineKey] {
			return nil, 0, errors.New("同じ組合せが重複しています。")
		}
		seen[lineKey] = true
		item.Horses = numbers
		if item.MethodCode == "" {
			item.MethodCode = "0"
		}
		allowedMethods := map[string]string{
			"1": "|0|", "2": "|0|", "3": "|0|1|2|3|", "4": "|0|1|2|3|",
			"5": "|0|1|2|3|", "6": "|0|1|2|3|4|", "7": "|0|1|2|3|6|",
			"8": "|0|1|2|3|4|5|6|7|8|",
		}
		if !strings.Contains(allowedMethods[item.BetTypeCode], "|"+item.MethodCode+"|") {
			return nil, 0, errors.New("方式を確認してください。")
		}
		checked = append(checked, checkedLocalItem{localVoteItem: item, RaceID: race.ID, CombinationKey: key})
		total += item.Units * 100
	}
	if total != request.ConfirmedTotalYen {
		return nil, 0, errors.New("合計金額が一致しません。")
	}
	return checked, total, nil
}

func submitLocalVote(c *gin.Context) {
	var request localVoteRequest
	if c.ShouldBindJSON(&request) != nil || !requestIDPattern.MatchString(request.ClientRequestID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "投票内容を確認してください。"})
		return
	}
	items, total, err := validateLocalVote(c, request)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	userID := currentUserID(c)
	var receipt string
	var submittedAt time.Time
	err = db(c).Transaction(func(tx *gorm.DB) error {
		var existing struct {
			ID            uint64
			ReceiptNumber string
			TotalYen      int
			SubmittedAt   time.Time
			SourceSystem  string
		}
		if err := tx.Raw("SELECT id, receipt_number, total_yen, submitted_at, source_system FROM jra_bet_orders WHERE user_id=? AND client_request_id=? LIMIT 1", userID, request.ClientRequestID).Scan(&existing).Error; err != nil {
			return err
		}
		if existing.ID != 0 {
			if existing.TotalYen != total || existing.SourceSystem != "regional_demo" {
				return errIdempotencyConflict
			}
			var lines []struct {
				RaceID         uint64
				BetTypeCode    string
				MethodCode     string
				CombinationKey string
				StakeYen       int
			}
			if err := tx.Raw("SELECT race_id, bet_type_code, method_code, combination_key, stake_yen FROM jra_bet_order_lines WHERE order_id=? ORDER BY line_number", existing.ID).Scan(&lines).Error; err != nil {
				return err
			}
			if len(lines) != len(items) {
				return errIdempotencyConflict
			}
			for i, line := range lines {
				if line.RaceID != items[i].RaceID || line.BetTypeCode != items[i].BetTypeCode || line.MethodCode != items[i].MethodCode || line.CombinationKey != items[i].CombinationKey || line.StakeYen != items[i].Units*100 {
					return errIdempotencyConflict
				}
			}
			receipt, submittedAt = existing.ReceiptNumber, existing.SubmittedAt
			return nil
		}
		if _, err := wallet.Apply(tx, userID, wallet.Movement{Direction: "debit", Reason: "local_bet", AmountYen: uint64(total), ReferenceKey: "bet:" + request.ClientRequestID}); err != nil {
			return err
		}
		submittedAt = time.Now().UTC()
		if err := tx.Exec("INSERT INTO jra_bet_orders (user_id,client_request_id,kind,status,source_system,submitted_at,total_yen) VALUES (?,?,'regular','demo_accepted','regional_demo',?,?)", userID, request.ClientRequestID, submittedAt, total).Error; err != nil {
			return err
		}
		var orderID uint64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&orderID).Error; err != nil || orderID == 0 {
			return errors.New("order creation failed")
		}
		receipt = fmt.Sprintf("LOCAL-%08d", orderID)
		if err := tx.Exec("UPDATE jra_bet_orders SET receipt_number=? WHERE id=?", receipt, orderID).Error; err != nil {
			return err
		}
		for i, item := range items {
			selection, _ := json.Marshal(map[string]any{"horses": item.Horses})
			if err := tx.Exec("INSERT INTO jra_bet_order_lines (order_id,line_number,race_id,bet_type_code,method_code,selection,combination_key,stake_yen,status) VALUES (?,?,?,?,?,?,?,?,'demo_accepted')", orderID, i+1, item.RaceID, item.BetTypeCode, item.MethodCode, string(selection), item.CombinationKey, item.Units*100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			c.JSON(422, gin.H{"error": "購入可能残高が不足しています。"})
			return
		}
		if errors.Is(err, errIdempotencyConflict) {
			c.JSON(409, gin.H{"error": "投票内容が変更されています。"})
			return
		}
		c.JSON(500, gin.H{"error": "投票を保存できませんでした。"})
		return
	}
	c.JSON(200, gin.H{"receiptNumber": receipt, "submittedAt": submittedAt.Format(time.RFC3339), "totalYen": total, "items": request.Items, "status": "demo_accepted"})
}
