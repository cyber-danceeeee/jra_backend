package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/go-sql-driver/mysql"
	"jra/internal/nacosconfig"
)

func main() {
	nacosCfg, err := nacosconfig.LoadFromEnv(context.Background())
	if err != nil {
		panic(err)
	}
	cfg, err := mysql.ParseDSN(nacosCfg.Database.Mysql.Dsn)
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
