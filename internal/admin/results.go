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

type payoutRule struct {
	BetTypeCode    string `json:"betTypeCode"`
	CombinationKey string `json:"combinationKey"`
	PayoutYen      uint64 `json:"payoutYen"`
}
type resultInput struct {
	SourceRef string       `json:"sourceRef"`
	Rules     []payoutRule `json:"rules"`
}

func payoutFor(stakeYen, rateYen uint64) (uint64, error) {
	if stakeYen == 0 || stakeYen%100 != 0 {
		return 0, errors.New("投注金額無效")
	}
	units := stakeYen / 100
	if rateYen > 0 && units > ^uint64(0)/rateYen {
		return 0, errors.New("派彩金額超出範圍")
	}
	return units * rateYen, nil
}

func validateRules(input resultInput) error {
	if len(strings.TrimSpace(input.SourceRef)) < 4 || len(input.SourceRef) > 128 || len(input.Rules) == 0 || len(input.Rules) > 100 {
		return errors.New("請填寫賽果來源與派彩規則（最多 128 字）")
	}
	seen := map[string]bool{}
	for _, rule := range input.Rules {
		if len(rule.BetTypeCode) != 1 || rule.BetTypeCode[0] < '1' || rule.BetTypeCode[0] > '8' || strings.TrimSpace(rule.CombinationKey) == "" || len(rule.CombinationKey) > 128 || rule.PayoutYen > 1_000_000_000 {
			return errors.New("派彩規則無效")
		}
		key := rule.BetTypeCode + ":" + rule.CombinationKey
		if seen[key] {
			return errors.New("派彩規則重複")
		}
		seen[key] = true
	}
	return nil
}

func saveResult(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input resultInput
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "賽果資料無效")
		return
	}
	if err := validateRules(input); err != nil {
		fail(c, 400, err.Error())
		return
	}
	encoded, _ := json.Marshal(input.Rules)
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var raceID uint64
		if err := tx.Raw("SELECT id FROM jra_races WHERE id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&raceID).Error; err != nil {
			return err
		}
		if raceID == 0 {
			return gorm.ErrRecordNotFound
		}
		var status string
		if err := tx.Raw("SELECT status FROM jra_race_results WHERE race_id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&status).Error; err != nil {
			return err
		}
		if status == "settled" {
			return errors.New("賽事已結算")
		}
		if status == "" {
			if err := tx.Exec("INSERT INTO jra_race_results (race_id,status,source_ref,payout_rules,entered_by) VALUES (?,'draft',?,?,?)", id, strings.TrimSpace(input.SourceRef), string(encoded), adminID(c)).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Exec("UPDATE jra_race_results SET source_ref=?,payout_rules=?,entered_by=? WHERE race_id=?", strings.TrimSpace(input.SourceRef), string(encoded), adminID(c), id).Error; err != nil {
				return err
			}
		}
		return auditAction(tx, adminID(c), "result.save", "race", id, `{}`)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到賽事")
		return
	}
	if err != nil {
		fail(c, 409, err.Error())
		return
	}
	c.JSON(200, gin.H{"raceId": id, "status": "draft"})
}

func settleRace(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var settledCount uint64
	var payoutTotal uint64
	var already bool
	err := db(c).Transaction(func(tx *gorm.DB) error {
		var result struct {
			ID          uint64
			Status      string
			SourceRef   string
			PayoutRules string
		}
		if err := tx.Raw("SELECT id,status,source_ref,CAST(payout_rules AS CHAR) payout_rules FROM jra_race_results WHERE race_id=? AND deleted_at IS NULL FOR UPDATE", id).Scan(&result).Error; err != nil {
			return err
		}
		if result.ID == 0 {
			return gorm.ErrRecordNotFound
		}
		if result.Status == "settled" {
			already = true
			return nil
		}
		if result.Status != "draft" {
			return errors.New("賽果尚未完成")
		}
		rules := []payoutRule{}
		if err := json.Unmarshal([]byte(result.PayoutRules), &rules); err != nil {
			return err
		}
		payoutMap := map[string]uint64{}
		for _, rule := range rules {
			payoutMap[rule.BetTypeCode+":"+rule.CombinationKey] = rule.PayoutYen
		}
		var lines []struct {
			ID             uint64
			OrderID        uint64
			UserID         uint64
			SettlementID   uint64
			BetTypeCode    string
			CombinationKey string
			StakeYen       uint64
		}
		if err := tx.Raw(`SELECT l.id,l.order_id,o.user_id,COALESCE(s.id,0) settlement_id,l.bet_type_code,l.combination_key,l.stake_yen
   FROM jra_bet_order_lines l JOIN jra_bet_orders o ON o.id=l.order_id
   LEFT JOIN jra_bet_settlements s ON s.order_line_id=l.id AND s.deleted_at IS NULL
   WHERE l.race_id=? AND l.deleted_at IS NULL AND o.deleted_at IS NULL AND (s.id IS NULL OR s.result_status='pending') ORDER BY l.id FOR UPDATE`, id).Scan(&lines).Error; err != nil {
			return err
		}
		for _, line := range lines {
			rate := payoutMap[line.BetTypeCode+":"+line.CombinationKey]
			payout, err := payoutFor(line.StakeYen, rate)
			if err != nil {
				return err
			}
			status := "lost"
			if payout > 0 {
				status = "won"
			}
			if err := tx.Exec(`INSERT INTO jra_bet_settlements (order_line_id,result_status,payout_yen,settled_at,source_ref)
				VALUES (?,?,?,UTC_TIMESTAMP(3),?) ON DUPLICATE KEY UPDATE result_status=VALUES(result_status),payout_yen=VALUES(payout_yen),settled_at=VALUES(settled_at),source_ref=VALUES(source_ref)`, line.ID, status, payout, result.SourceRef).Error; err != nil {
				return err
			}
			if err := tx.Exec("UPDATE jra_bet_order_lines SET status=? WHERE id=?", status, line.ID).Error; err != nil {
				return err
			}
			if payout > 0 {
				reference := fmt.Sprintf("settlement:%d", line.ID)
				if line.SettlementID != 0 {
					var count uint64
					if err := tx.Raw("SELECT COUNT(*) FROM jra_wallet_transactions WHERE user_id=? AND reference_key LIKE ?", line.UserID, fmt.Sprintf("resettlement:%d:%%", line.ID)).Scan(&count).Error; err != nil {
						return err
					}
					reference = fmt.Sprintf("resettlement:%d:%d", line.ID, count+1)
				}
				if _, err := wallet.Apply(tx, line.UserID, wallet.Movement{Direction: "credit", Reason: "bet_payout", AmountYen: payout, ReferenceKey: reference}); err != nil {
					return err
				}
			}
			payoutTotal += payout
			settledCount++
		}
		if err := tx.Exec("UPDATE jra_race_results SET status='settled',confirmed_by=?,confirmed_at=UTC_TIMESTAMP(3) WHERE id=?", adminID(c), result.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE jra_races SET status='settled' WHERE id=?", id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE jra_bet_orders o SET status='settled' WHERE o.id IN
   (SELECT x.order_id FROM jra_bet_order_lines x WHERE x.race_id=?) AND NOT EXISTS
   (SELECT 1 FROM jra_bet_order_lines pending LEFT JOIN jra_bet_settlements s ON s.order_line_id=pending.id AND s.deleted_at IS NULL
    WHERE pending.order_id=o.id AND pending.deleted_at IS NULL AND (s.id IS NULL OR s.result_status='pending'))`, id).Error; err != nil {
			return err
		}
		detail, _ := json.Marshal(gin.H{"settledCount": settledCount, "payoutYen": payoutTotal})
		return auditAction(tx, adminID(c), "result.settle", "race", id, string(detail))
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "找不到賽果草稿")
		return
	}
	if err != nil {
		fail(c, 409, "無法結算賽事："+err.Error())
		return
	}
	c.JSON(200, gin.H{"raceId": id, "alreadySettled": already, "settledCount": settledCount, "payoutYen": payoutTotal})
}
