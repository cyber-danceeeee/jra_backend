package client

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"jra/internal/wallet"
)

var jst = time.FixedZone("JST", 9*60*60)

func inquiry(c *gin.Context) {
	userID := currentUserID(c)
	var data map[string]any
	if err := fixture("inquiry", &data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inquiry unavailable"})
		return
	}
	var orders []struct {
		ID            uint64
		ReceiptNumber string
		SubmittedAt   time.Time
		TotalYen      int
	}
	if err := db(c).Raw(`SELECT o.id, o.receipt_number, o.submitted_at, o.total_yen
		FROM jra_bet_orders o WHERE o.user_id = ? AND o.deleted_at IS NULL AND o.source_system = 'local_demo'
		ORDER BY o.submitted_at DESC, o.id DESC LIMIT 100`, userID).Scan(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inquiry unavailable"})
		return
	}
	currentBalance, err := wallet.Balance(db(c), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "残高を取得できませんでした。"})
		return
	}
	start := time.Now().In(jst)
	todayStart := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, jst).UTC()
	previousStart := todayStart.Add(-24 * time.Hour)
	var totalPurchase, dailyPurchase, previousPurchase, totalRefund, dailyRefund uint64
	queries := []struct {
		sql    string
		args   []any
		target *uint64
	}{
		{"SELECT COALESCE(SUM(total_yen),0) FROM jra_bet_orders WHERE user_id=? AND deleted_at IS NULL AND source_system='local_demo'", []any{userID}, &totalPurchase},
		{"SELECT COALESCE(SUM(total_yen),0) FROM jra_bet_orders WHERE user_id=? AND deleted_at IS NULL AND source_system='local_demo' AND submitted_at>=?", []any{userID, todayStart}, &dailyPurchase},
		{"SELECT COALESCE(SUM(total_yen),0) FROM jra_bet_orders WHERE user_id=? AND deleted_at IS NULL AND source_system='local_demo' AND submitted_at>=? AND submitted_at<?", []any{userID, previousStart, todayStart}, &previousPurchase},
		{"SELECT COALESCE(SUM(s.payout_yen),0) FROM jra_bet_settlements s JOIN jra_bet_order_lines l ON l.id=s.order_line_id JOIN jra_bet_orders o ON o.id=l.order_id WHERE o.user_id=? AND s.deleted_at IS NULL", []any{userID}, &totalRefund},
		{"SELECT COALESCE(SUM(s.payout_yen),0) FROM jra_bet_settlements s JOIN jra_bet_order_lines l ON l.id=s.order_line_id JOIN jra_bet_orders o ON o.id=l.order_id WHERE o.user_id=? AND s.deleted_at IS NULL AND s.settled_at>=?", []any{userID, todayStart}, &dailyRefund},
	}
	for _, query := range queries {
		if err := db(c).Raw(query.sql, query.args...).Scan(query.target).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "照会情報を取得できませんでした。"})
			return
		}
	}
	data["balance"] = map[string]any{"balance": currentBalance, "available": currentBalance, "limit": currentBalance, "totalPurchase": totalPurchase, "dailyPurchase": dailyPurchase, "totalRefund": totalRefund, "dailyRefund": dailyRefund, "availableCount": nil}
	receipts := map[string]any{"today": []any{}, "previous": []any{}}
	todayRows := []any{}
	previousRows := []any{}
	history := data["history"].([]any)
	var latest any
	today := time.Now().In(jst).Format("2006-01-02")
	for _, order := range orders {
		var lines []struct {
			CombinationKey string
			BetTypeCode    string
			Venue          string
			RaceNumber     uint8
			StakeYen       int
			RefundAmount   uint64
		}
		if err := db(c).Raw(`SELECT l.combination_key,COALESCE(l.bet_type_code,'') bet_type_code,COALESCE(v.name,'') venue,COALESCE(r.race_number,0) race_number,l.stake_yen, COALESCE(s.payout_yen,0) refund_amount
			FROM jra_bet_order_lines l LEFT JOIN jra_bet_settlements s ON s.order_line_id=l.id AND s.deleted_at IS NULL
			LEFT JOIN jra_races r ON r.id=l.race_id LEFT JOIN jra_meetings m ON m.id=r.meeting_id LEFT JOIN jra_venues v ON v.id=m.venue_id
			WHERE l.order_id = ? AND l.deleted_at IS NULL ORDER BY l.line_number`, order.ID).Scan(&lines).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "inquiry unavailable"})
			return
		}
		entries := make([]any, 0, len(lines))
		var orderRefund uint64
		for _, line := range lines {
			orderRefund += line.RefundAmount
			betTypes := map[string]string{"1": "単勝", "2": "複勝", "3": "枠連", "4": "馬連", "5": "ワイド", "6": "馬単", "7": "３連複", "8": "３連単"}
			entries = append(entries, map[string]any{"race": line.Venue + " " + fmt.Sprintf("%dR", line.RaceNumber), "betType": betTypes[line.BetTypeCode], "combination": line.CombinationKey, "amount": line.StakeYen, "refundAmount": line.RefundAmount})
		}
		clock := order.SubmittedAt.In(jst)
		venue := ""
		raceNumber := uint8(0)
		if len(lines) > 0 {
			venue = lines[0].Venue
			raceNumber = lines[0].RaceNumber
		}
		record := map[string]any{
			"id": "local-" + order.ReceiptNumber, "receiptNumber": order.ReceiptNumber,
			"date": clock.Format("2006-01-02"), "time": clock.Format("15:04"),
			"category": "JRA", "venue": venue, "raceNumber": raceNumber,
			"entries": entries, "count": len(entries), "purchaseAmount": order.TotalYen,
			"totalAmount": order.TotalYen, "refundAmount": orderRefund, "localDemo": true,
		}
		if latest == nil {
			latest = record
		}
		history = append([]any{record}, history...)
		if clock.Format("2006-01-02") == today {
			todayRows = append([]any{record}, todayRows...)
		} else if clock.Format("2006-01-02") == previousStart.In(jst).Format("2006-01-02") {
			previousRows = append([]any{record}, previousRows...)
		}
	}
	data["latest"] = latest
	receipts["today"] = todayRows
	receipts["previous"] = previousRows
	data["receiptSummaries"] = map[string]any{
		"today":    map[string]any{"receiptCount": len(todayRows), "totalPurchase": totalPurchase, "dailyPurchase": dailyPurchase, "totalRefund": totalRefund, "dailyRefund": dailyRefund, "limit": currentBalance, "availableCount": nil},
		"previous": map[string]any{"receiptCount": len(previousRows), "totalPurchase": totalPurchase, "dailyPurchase": previousPurchase, "totalRefund": totalRefund, "dailyRefund": nil, "limit": currentBalance, "availableCount": nil},
	}
	data["receipts"] = receipts
	data["history"] = history
	c.JSON(http.StatusOK, data)
}
