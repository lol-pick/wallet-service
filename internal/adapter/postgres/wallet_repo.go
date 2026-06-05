package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type WalletRepo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{pool: pool}
}

func (r *WalletRepo) Deposit(ctx context.Context, walletID uuid.UUID, amount int64) (int64, error) {
	const q = `
		INSERT INTO wallets (id, balance) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET balance = wallets.balance + EXCLUDED.balance
		RETURNING balance
	`
	var balance int64
	err := r.pool.QueryRow(ctx, q, walletID, amount).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("postgres deposit: %w", err)
	}
	return balance, nil
}

func (r *WalletRepo) Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) (int64, error) {
	const q = `
		WITH existing AS (
			SELECT balance FROM wallets WHERE id = $1
		),
		updated AS (
			UPDATE wallets SET balance = balance - $2
			WHERE id = $1 AND balance >= $2
			RETURNING balance
		)
		SELECT
			CASE
				WHEN NOT EXISTS (SELECT 1 FROM existing)  THEN 'not_found'
				WHEN EXISTS     (SELECT 1 FROM updated)   THEN 'ok'
				ELSE 'insufficient'
			END AS status,
			COALESCE(
				(SELECT balance FROM updated),
				(SELECT balance FROM existing),
				0
			) AS balance
	`
	var status string
	var balance int64
	err := r.pool.QueryRow(ctx, q, walletID, amount).Scan(&status, &balance)
	if err != nil {
		return 0, fmt.Errorf("postgres withdraw: %w", err)
	}
	switch status {
	case "ok":
		return balance, nil
	case "not_found":
		return 0, domain.ErrWalletNotFound
	case "insufficient":
		return 0, domain.ErrInsufficientFunds
	default:
		return 0, fmt.Errorf("postgres withdraw: unexpected status %q", status)
	}
}

func (r *WalletRepo) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	const q = `SELECT balance FROM wallets WHERE id = $1`
	var balance int64
	err := r.pool.QueryRow(ctx, q, walletID).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrWalletNotFound
		}
		return 0, fmt.Errorf("postgres get balance: %w", err)
	}
	return balance, nil
}
