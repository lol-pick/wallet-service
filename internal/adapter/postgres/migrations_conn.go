package postgres

import (
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func openSQLDB(pool *pgxpool.Pool) (*sql.DB, error) {
	cfg := pool.Config().ConnConfig.Copy()
	connStr := stdlib.RegisterConnConfig(cfg)
	return sql.Open("pgx", connStr)
}
