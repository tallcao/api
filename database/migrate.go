package database

import (
	"api/config"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(cfg config.Config) {
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	m, err := migrate.New(
		"file://.database//migrations",
		dbURL,
	)
	if err != nil {
		log.Fatal("Migration init error:", err)
	}
	if err := m.Up(); err != nil && err.Error() != "no change" {
		log.Fatal("Migration up error:", err)
	}
}

// 命令行使用
// migrate -path ./database/migrations -database "postgres://youruser:yourpassword@localhost:5432/yourdb?sslmode=disable" up
