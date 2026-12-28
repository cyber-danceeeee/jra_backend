package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"jra/internal/nacosconfig"
)

func digits(count int) (string, error) {
	bytes := make([]byte, count)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	for index := range bytes {
		bytes[index] = '0' + bytes[index]%10
	}
	return string(bytes), nil
}

func main() {
	if _, err := os.Stat(".demo-login.local"); err == nil {
		fmt.Println("Demo login already exists in .demo-login.local")
		return
	}
	cfg, err := nacosconfig.LoadFromEnv(context.Background())
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("mysql", cfg.Database.Mysql.Dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		panic(err)
	}
	member, err := digits(8)
	if err != nil {
		panic(err)
	}
	pin, err := digits(4)
	if err != nil {
		panic(err)
	}
	pars, err := digits(4)
	if err != nil {
		panic(err)
	}
	pinHash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	parsHash, err := bcrypt.GenerateFromPassword([]byte(pars), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	tx, err := db.Begin()
	if err != nil {
		panic(err)
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT INTO jra_users (external_ref, display_name) VALUES (?, 'Local demo')", "local:"+member)
	if err != nil {
		panic(err)
	}
	userID, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}
	if _, err := tx.Exec("INSERT INTO jra_login_credentials (user_id, member_number, pin_hash, pars_hash) VALUES (?, ?, ?, ?)", userID, member, string(pinHash), string(parsHash)); err != nil {
		panic(err)
	}
	if _, err := tx.Exec("INSERT INTO jra_wallets (user_id, balance_yen) VALUES (?, 0)", userID); err != nil {
		panic(err)
	}
	if err := tx.Commit(); err != nil {
		panic(err)
	}
	text := fmt.Sprintf("Local demo login (created %s)\n加入者番号: %s\n暗証番号: %s\nP-ARS番号: %s\n", time.Now().Format(time.RFC3339), member, pin, pars)
	if err := os.WriteFile(".demo-login.local", []byte(text), 0600); err != nil {
		panic(err)
	}
	fmt.Println("Created local demo account; credentials are in .demo-login.local")
}
