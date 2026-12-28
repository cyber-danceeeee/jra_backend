package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"jra/internal/nacosconfig"
	"jra/internal/wallet"
)

func demoMember() (string, error) {
	content, err := os.ReadFile(".demo-login.local")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.HasPrefix(line, "加入者番号: ") {
			return strings.TrimPrefix(line, "加入者番号: "), nil
		}
	}
	return "", fmt.Errorf("demo member number missing")
}

func main() {
	direction := flag.String("direction", "", "credit or debit")
	amount := flag.Uint64("amount", 0, "positive amount in yen")
	flag.Parse()
	if *direction != "credit" && *direction != "debit" {
		panic("direction must be credit or debit")
	}
	if *amount == 0 {
		panic("amount must be positive")
	}
	member, err := demoMember()
	if err != nil {
		panic(err)
	}
	cfg, err := nacosconfig.LoadFromEnv(context.Background())
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(mysql.Open(cfg.Database.Mysql.Dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	var userID uint64
	if err := db.Raw(`SELECT u.id FROM jra_users u JOIN jra_login_credentials c ON c.user_id=u.id
		WHERE c.member_number=? AND c.deleted_at IS NULL AND u.deleted_at IS NULL LIMIT 1`, member).Scan(&userID).Error; err != nil || userID == 0 {
		panic("demo account unavailable")
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		panic(err)
	}
	reference := "manual:" + hex.EncodeToString(random)
	var balance uint64
	if err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		balance, err = wallet.Apply(tx, userID, wallet.Movement{Direction: *direction, Reason: "manual_adjustment", AmountYen: *amount, ReferenceKey: reference})
		return err
	}); err != nil {
		panic(err)
	}
	fmt.Printf("Local wallet %s %d JPY; balance: %d JPY\n", *direction, *amount, balance)
}
