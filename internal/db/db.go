package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aashishdubey1/ledgerly/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)


func NewDbPool(cfg config.DBConfig) (*pgxpool.Pool, error) {

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",cfg.User,cfg.Password,cfg.Host,cfg.Port,cfg.Name)

	poolCfg,err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil,fmt.Errorf("unable to parse connection string: %w",err)
	}

	poolCfg.MaxConns = 10 
	poolCfg.MinConns = 2 
	poolCfg.MaxConnIdleTime = 30 * time.Minute

	ctx,cancel := context.WithTimeout(context.Background(),5*time.Second)

	defer cancel()

	db,err := pgxpool.NewWithConfig(ctx,poolCfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w",err)
	}

	if err := db.Ping(context.Background());err != nil {
		db.Close()
		return nil, fmt.Errorf("databased ping failed: %w",err)
	}
	log.Println("[INIT] Database connection pool established successfully.")
	return db,nil
}

