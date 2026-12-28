package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"jra/internal/wallet"
)

type betEditInput struct {
	RaceID         uint64 `json:"raceId"`
	BetTypeCode    string `json:"betTypeCode"`
	CombinationKey string `json:"combinationKey"`
	StakeYen       uint64 `json:"stakeYen"`
	Reason         string `json:"reason"`
	Expected       struct {
		RaceID         uint64 `json:"raceId"`
		BetTypeCode    string `json:"betTypeCode"`
		CombinationKey string `json:"combinationKey"`
		StakeYen       uint64 `json:"stakeYen"`
		PayoutYen      uint64 `json:"payoutYen"`
		Status         string `json:"status"`
	} `json:"expected"`
}

func editDelta(oldStake, newStake, oldPayout, newPayout uint64) (string, uint64) {
	oldNet := int64(oldPayout) - int64(oldStake)
	newNet := int64(newPayout) - int64(newStake)
	difference := newNet - oldNet
	if difference < 0 {
		return "debit", uint64(-difference)
	}
	return "credit", uint64(difference)
}

func updateBet(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input betEditInput
	if c.ShouldBindJSON(&input) != nil || input.RaceID == 0 || len(input.BetTypeCode) != 1 || input.BetTypeCode[0] < '1' || input.BetTypeCode[0] > '8' || len(strings.TrimSpace(input.CombinationKey)) == 0 || len(input.CombinationKey) > 128 || input.StakeYen == 0 || input.StakeYen > 999900 || input.StakeYen%100 != 0 || len(strings.TrimSpace(input.Reason)) < 4 || len(input.Reason) > 500 {
		fail(c, 400, "請填妥賽事、式別、組合、100 円倍數金額及修改原因")
		return
	}
	input.CombinationKey = strings.TrimSpace(input.CombinationKey)
	var response gin.H
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var line struct {
			ID             uint64
			OrderID        uint64
			RaceID         uint64
			BetTypeCode    string
			CombinationKey string
			StakeYen       uint64
			Status         string
		}
		if err := tx.Raw(`SELECT id,order_id,COALESCE(race_id,0) race_id,COALESCE(bet_type_code,'') bet_type_code,combination_key,stake_yen,status
			FROM jra_bet_order_lines WHERE id=? AND deleted_at IS NULL FOR UPDATE`, id).Scan(&line).Error; err != nil {
			return err
		}
		if line.ID == 0 {
			return gorm.ErrRecordNotFound
		}
		if line.RaceID == 0 {
			return errors.New("目前只支援修改一般賽事投注")
		}
		if line.StakeYen > 1_000_000_000_000 {
			return errors.New("原投注金額超出可編輯範圍")
		}
		var order struct {
			ID, UserID, TotalYen uint64
			ReceiptNumber        string
		}
		if err := tx.Raw("SELECT id,user_id,total_yen,receipt_number FROM jra_bet_orders WHERE id=? AND deleted_at IS NULL FOR UPDATE", line.OrderID).Scan(&order).Error; err != nil {
			return err
		}
		if order.ID == 0 {
			return gorm.ErrRecordNotFound
		}
		var settlement struct {
			ID, PayoutYen uint64
			ResultStatus  string
		}
		if err := tx.Raw("SELECT id,payout_yen,result_status FROM jra_bet_settlements WHERE order_line_id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&settlement).Error; err != nil {
			return err
		}
		if settlement.PayoutYen > 1_000_000_000_000 {
			return errors.New("原派彩金額超出可編輯範圍")
		}
		if input.Expected.RaceID != line.RaceID || input.Expected.BetTypeCode != line.BetTypeCode || input.Expected.CombinationKey != line.CombinationKey || input.Expected.StakeYen != line.StakeYen || input.Expected.PayoutYen != settlement.PayoutYen || input.Expected.Status != line.Status {
			return errors.New("注單已變更，請重新整理後再編輯")
		}
		var raceID uint64
		if err := tx.Raw("SELECT id FROM jra_races WHERE id=? AND deleted_at IS NULL", input.RaceID).Scan(&raceID).Error; err != nil {
			return err
		}
		if raceID == 0 {
			return errors.New("找不到賽事")
		}
		var result struct{ Status, SourceRef, PayoutRules string }
		if err := tx.Raw("SELECT status,source_ref,CAST(payout_rules AS CHAR) payout_rules FROM jra_race_results WHERE race_id=? AND deleted_at IS NULL FOR UPDATE", input.RaceID).Scan(&result).Error; err != nil {
			return err
		}
		newStatus := "demo_accepted"
		newPayout := uint64(0)
		if result.Status == "settled" {
			var rules []payoutRule
			if err := json.Unmarshal([]byte(result.PayoutRules), &rules); err != nil {
				return err
			}
			for _, rule := range rules {
				if rule.BetTypeCode == input.BetTypeCode && rule.CombinationKey == input.CombinationKey {
					var err error
					newPayout, err = payoutFor(input.StakeYen, rule.PayoutYen)
					if err != nil {
						return err
					}
					break
				}
			}
			newStatus = "lost"
			if newPayout > 0 {
				newStatus = "won"
			}
		}
		if order.TotalYen < line.StakeYen || order.TotalYen-line.StakeYen > 1_000_000_000_000-input.StakeYen {
			return errors.New("投注總額超出範圍")
		}
		newTotal := order.TotalYen - line.StakeYen + input.StakeYen
		selection, _ := json.Marshal(gin.H{"combinationKey": input.CombinationKey})
		if err := tx.Exec(`UPDATE jra_bet_order_lines SET race_id=?,bet_type_code=?,combination_key=?,selection=?,stake_yen=?,status=? WHERE id=?`, input.RaceID, input.BetTypeCode, input.CombinationKey, string(selection), input.StakeYen, newStatus, id).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE jra_bet_orders SET total_yen=? WHERE id=?", newTotal, order.ID).Error; err != nil {
			return err
		}
		if settlement.ID == 0 && result.Status == "settled" {
			if err := tx.Exec("INSERT INTO jra_bet_settlements (order_line_id,result_status,payout_yen,settled_at,source_ref) VALUES (?,?,?,UTC_TIMESTAMP(3),?)", id, newStatus, newPayout, result.SourceRef).Error; err != nil {
				return err
			}
		} else if settlement.ID != 0 {
			if result.Status == "settled" {
				if err := tx.Exec("UPDATE jra_bet_settlements SET result_status=?,payout_yen=?,settled_at=UTC_TIMESTAMP(3),source_ref=? WHERE id=?", newStatus, newPayout, result.SourceRef, settlement.ID).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Exec("UPDATE jra_bet_settlements SET result_status='pending',payout_yen=0,settled_at=NULL,source_ref=NULL WHERE id=?", settlement.ID).Error; err != nil {
					return err
				}
			}
		}
		var pending uint64
		if err := tx.Raw(`SELECT COUNT(*) FROM jra_bet_order_lines l LEFT JOIN jra_bet_settlements s ON s.order_line_id=l.id AND s.deleted_at IS NULL
			WHERE l.order_id=? AND l.deleted_at IS NULL AND (s.id IS NULL OR s.result_status='pending')`, order.ID).Scan(&pending).Error; err != nil {
			return err
		}
		orderStatus := "settled"
		if pending > 0 {
			orderStatus = "demo_accepted"
		}
		if err := tx.Exec("UPDATE jra_bet_orders SET status=? WHERE id=?", orderStatus, order.ID).Error; err != nil {
			return err
		}
		direction, amount := editDelta(line.StakeYen, input.StakeYen, settlement.PayoutYen, newPayout)
		if amount > 0 {
			var editCount uint64
			if err := tx.Raw("SELECT COUNT(*) FROM jra_admin_audit WHERE action='bet.edit' AND target_type='bet' AND target_id=?", id).Scan(&editCount).Error; err != nil {
				return err
			}
			if _, err := wallet.Apply(tx, order.UserID, wallet.Movement{Direction: direction, Reason: "bet_correction", AmountYen: amount, ReferenceKey: fmt.Sprintf("bet-edit:%d:%d", id, editCount+1)}); err != nil {
				return err
			}
		}
		detail, _ := json.Marshal(gin.H{"receiptNumber": order.ReceiptNumber, "reason": strings.TrimSpace(input.Reason), "before": gin.H{"raceId": line.RaceID, "betTypeCode": line.BetTypeCode, "combinationKey": line.CombinationKey, "stakeYen": line.StakeYen, "status": line.Status, "payoutYen": settlement.PayoutYen}, "after": gin.H{"raceId": input.RaceID, "betTypeCode": input.BetTypeCode, "combinationKey": input.CombinationKey, "stakeYen": input.StakeYen, "status": newStatus, "payoutYen": newPayout}})
		if err := auditAction(tx, adminID(c), "bet.edit", "bet", id, string(detail)); err != nil {
			return err
		}
		response = gin.H{"receiptNumber": order.ReceiptNumber, "status": newStatus, "payoutYen": newPayout, "totalYen": newTotal}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到注單")
		return
	}
	if errors.Is(err, wallet.ErrInsufficientFunds) {
		fail(c, 422, "餘額不足以扣回派彩或增加投注金額；請先處理用戶餘額")
		return
	}
	if err != nil {
		fail(c, 409, err.Error())
		return
	}
	c.JSON(200, response)
}
