package wallet

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrInsufficientFunds = errors.New("insufficient balance")
var ErrReferenceConflict = errors.New("reference already used for another balance change")

const maxBalanceYen uint64 = 1_000_000_000_000

type Movement struct {
	Direction    string
	Reason       string
	AmountYen    uint64
	ReferenceKey string
}

func Balance(db *gorm.DB, userID uint64) (uint64, error) {
	var balance uint64
	err := db.Raw("SELECT balance_yen FROM jra_wallets WHERE user_id = ? AND deleted_at IS NULL LIMIT 1", userID).Scan(&balance).Error
	return balance, err
}

func nextBalance(balance uint64, movement Movement) (uint64, error) {
	if movement.AmountYen == 0 || movement.AmountYen > maxBalanceYen {
		return 0, errors.New("invalid amount")
	}
	switch movement.Direction {
	case "credit":
		if balance > maxBalanceYen-movement.AmountYen {
			return 0, errors.New("balance limit exceeded")
		}
		return balance + movement.AmountYen, nil
	case "debit":
		if balance < movement.AmountYen {
			return 0, ErrInsufficientFunds
		}
		return balance - movement.AmountYen, nil
	default:
		return 0, errors.New("invalid direction")
	}
}

// Apply must run inside the caller's transaction. The wallet row is locked until commit.
func Apply(tx *gorm.DB, userID uint64, movement Movement) (uint64, error) {
	if userID == 0 || len(movement.Reason) == 0 || len(movement.Reason) > 32 || len(movement.ReferenceKey) == 0 || len(movement.ReferenceKey) > 100 {
		return 0, errors.New("invalid balance change")
	}
	if err := tx.Exec("INSERT IGNORE INTO jra_wallets (user_id, balance_yen) VALUES (?, 0)", userID).Error; err != nil {
		return 0, err
	}
	var row struct {
		ID         uint64
		BalanceYen uint64
	}
	if err := tx.Raw("SELECT id, balance_yen FROM jra_wallets WHERE user_id = ? AND deleted_at IS NULL FOR UPDATE", userID).Scan(&row).Error; err != nil {
		return 0, err
	}
	if row.ID == 0 {
		return 0, errors.New("wallet unavailable")
	}
	var prior struct {
		Direction string
		AmountYen uint64
	}
	if err := tx.Raw("SELECT direction, amount_yen FROM jra_wallet_transactions WHERE user_id = ? AND reference_key = ? LIMIT 1", userID, movement.ReferenceKey).Scan(&prior).Error; err != nil {
		return 0, err
	}
	if prior.Direction != "" {
		if prior.Direction != movement.Direction || prior.AmountYen != movement.AmountYen {
			return 0, ErrReferenceConflict
		}
		return row.BalanceYen, nil
	}
	next, err := nextBalance(row.BalanceYen, movement)
	if err != nil {
		return 0, err
	}
	if err := tx.Exec("UPDATE jra_wallets SET balance_yen = ? WHERE id = ?", next, row.ID).Error; err != nil {
		return 0, err
	}
	if err := tx.Exec(`INSERT INTO jra_wallet_transactions
		(user_id, wallet_id, direction, reason, amount_yen, balance_after_yen, reference_key)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, row.ID, movement.Direction, movement.Reason, movement.AmountYen, next, movement.ReferenceKey).Error; err != nil {
		return 0, fmt.Errorf("record balance change: %w", err)
	}
	return next, nil
}
