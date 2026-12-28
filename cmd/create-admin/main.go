package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"jra/internal/nacosconfig"
)

func main() {
	username := os.Getenv("JRA_ADMIN_USERNAME")
	password := os.Getenv("JRA_ADMIN_PASSWORD")
	if username == "" || len(password) < 12 {
		panic("set JRA_ADMIN_USERNAME and JRA_ADMIN_PASSWORD (at least 12 characters)")
	}
	cfg, err := nacosconfig.LoadFromEnv(context.Background())
	if err != nil {
		panic(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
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
	_, err = db.Exec("INSERT INTO jra_admin_users (username, display_name, password_hash) VALUES (?,?,?)", username, username, string(hash))
	if err != nil {
		panic(err)
	}
	fmt.Println("Administrator created:", username)
}
