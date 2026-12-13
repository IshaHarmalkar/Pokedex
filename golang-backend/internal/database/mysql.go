package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"pokedex/config"
	"time"

	"github.com/go-sql-driver/mysql"
)

func Connect(cfg *config.Config) (*sql.DB, error) {

	mysqlConfig := mysql.Config{
		User:      cfg.DBUser,
		Passwd:    cfg.DBPassword,
		Net:       "tcp",
		Addr:      net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		DBName:    cfg.DBName,
		ParseTime: true,
		Loc:       time.Local,
		Params: map[string]string{
			"charset": "utf8mb4",
		},
	}

	db, err := sql.Open("mysql", mysqlConfig.FormatDSN())

	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}


	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
    db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)


    //verify connection
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()


	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	return db, nil


}