package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lol-pick/wallet-service/internal/domain"
)

func setupRepo(t *testing.T) (*WalletRepo, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("WALLET_TEST_PG")
	if dsn == "" {
		t.Skip("WALLET_TEST_PG not set; skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	if err := RunMigrations(pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return New(pool), pool
}

func TestRepo_DepositCreatesAndAccumulates(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	ctx := context.Background()
	id := uuid.New()

	bal, err := repo.Deposit(ctx, id, 500)
	if err != nil || bal != 500 {
		t.Fatalf("first deposit: bal=%d err=%v", bal, err)
	}
	bal, err = repo.Deposit(ctx, id, 250)
	if err != nil || bal != 750 {
		t.Fatalf("second deposit: bal=%d err=%v", bal, err)
	}
}

func TestRepo_GetBalance(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	ctx := context.Background()

	if _, err := repo.GetBalance(ctx, uuid.New()); !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("expected ErrWalletNotFound, got %v", err)
	}
	id := uuid.New()
	_, _ = repo.Deposit(ctx, id, 1234)
	bal, err := repo.GetBalance(ctx, id)
	if err != nil || bal != 1234 {
		t.Fatalf("bal=%d err=%v", bal, err)
	}
}

func TestRepo_Withdraw_OK(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	ctx := context.Background()
	id := uuid.New()
	_, _ = repo.Deposit(ctx, id, 1000)

	bal, err := repo.Withdraw(ctx, id, 300)
	if err != nil || bal != 700 {
		t.Fatalf("withdraw: bal=%d err=%v", bal, err)
	}
}

func TestRepo_Withdraw_NotFound(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	_, err := repo.Withdraw(context.Background(), uuid.New(), 100)
	if !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("expected ErrWalletNotFound, got %v", err)
	}
}

func TestRepo_Withdraw_InsufficientFunds(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	ctx := context.Background()
	id := uuid.New()
	_, _ = repo.Deposit(ctx, id, 100)
	_, err := repo.Withdraw(ctx, id, 500)
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}

func TestRepo_Concurrent_NoLostUpdates(t *testing.T) {
	repo, pool := setupRepo(t)
	defer pool.Close()
	ctx := context.Background()
	id := uuid.New()

	const startBalance = 1_000_000
	if _, err := repo.Deposit(ctx, id, startBalance); err != nil {
		t.Fatalf("seed: %v", err)
	}

	const (
		total         = 1000
		deposits      = 600
		withdraws     = 400
		depositAmount = 100
		withdrawAmt   = 50
	)

	var (
		wg          sync.WaitGroup
		errCount    atomic.Int64
		insufficCnt atomic.Int64
	)
	wg.Add(total)
	for i := 0; i < total; i++ {
		i := i
		go func() {
			defer wg.Done()
			var err error
			if i < deposits {
				_, err = repo.Deposit(ctx, id, depositAmount)
			} else {
				_, err = repo.Withdraw(ctx, id, withdrawAmt)
			}
			if err == nil {
				return
			}
			if errors.Is(err, domain.ErrInsufficientFunds) {
				insufficCnt.Add(1)
				return
			}
			t.Errorf("unexpected error: %v", err)
			errCount.Add(1)
		}()
	}
	wg.Wait()

	if errCount.Load() != 0 {
		t.Fatalf("got %d unexpected errors (5XX-equivalent)", errCount.Load())
	}

	finalBal, err := repo.GetBalance(ctx, id)
	if err != nil {
		t.Fatalf("get balance: %v", err)
	}
	want := int64(startBalance) + int64(deposits)*depositAmount - int64(withdraws)*withdrawAmt
	if finalBal != want {
		t.Fatalf("balance mismatch: got %d, want %d (lost update?)", finalBal, want)
	}
	t.Logf("OK: 1000 ops on one wallet, final balance %d, %d insufficient", finalBal, insufficCnt.Load())
}
