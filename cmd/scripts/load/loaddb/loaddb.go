package loaddb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func Connect(legacyParams string) (*pgxpool.Pool, *sql.DB, error) {
	if err := godotenv.Load(); err != nil {
		return nil, nil, fmt.Errorf("erro ao carregar .env: %w", err)
	}

	newURL := os.Getenv("DATABASE_URL_LOAD")
	if newURL == "" {
		return nil, nil, errors.New("DATABASE_URL_LOAD não definida")
	}

	newPool, err := pgxpool.New(context.Background(), newURL)
	if err != nil {
		return nil, nil, fmt.Errorf("erro ao conectar no PostgreSQL: %w", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s%s",
		os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"),
		os.Getenv("MYSQL_PORT"), os.Getenv("MYSQL_DATABASE"), legacyParams)
	oldDB, err := sql.Open("mysql", dsn)
	if err != nil {
		newPool.Close()
		return nil, nil, fmt.Errorf("erro na conexão com o banco MySQL: %w", err)
	}

	return newPool, oldDB, nil
}
