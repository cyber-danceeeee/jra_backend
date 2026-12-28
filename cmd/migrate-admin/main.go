package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/go-sql-driver/mysql"
)

func main() {
	dsn := os.Getenv("JRA_DB_DSN")
	if dsn == "" {
		panic("set JRA_DB_DSN")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		panic(err)
	}
	cfg.MultiStatements = true
	data, err := os.ReadFile("database/007_admin.sql")
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		panic(err)
	}
	if _, err := db.Exec(string(data)); err != nil {
		panic(err)
	}
	fmt.Println("Admin migration applied")
}
