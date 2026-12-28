package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dsn := os.Getenv("JRA_DB_DSN")
	username := os.Getenv("JRA_ADMIN_USERNAME")
	password := os.Getenv("JRA_ADMIN_PASSWORD")
	if dsn == "" || username == "" || len(password) < 12 {
		panic("set JRA_DB_DSN, JRA_ADMIN_USERNAME and JRA_ADMIN_PASSWORD (at least 12 characters)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("mysql", dsn)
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
