package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type mockRepo struct {
	balances map[uuid.UUID]int64
	err      error
}

func newMockRepo() *mockRepo { return &mockRepo{balances: map[uuid.UUID]int64{}} }

func (m *mockRepo) Deposit(_ context.Context, id uuid.UUID, amount int64) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.balances[id] += amount
	return m.balances[id], nil
}
func (m *mockRepo) Withdraw(_ context.Context, id uuid.UUID, amount int64) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	cur, ok := m.balances[id]
	if !ok {
		return 0, domain.ErrWalletNotFound
	}
	if cur < amount {
		return 0, domain.ErrInsufficientFunds
	}
	m.balances[id] = cur - amount
	return m.balances[id], nil
}
func (m *mockRepo) GetBalance(_ context.Context, id uuid.UUID) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	v, ok := m.balances[id]
	if !ok {
		return 0, domain.ErrWalletNotFound
	}
	return v, nil
}

func TestApply_DepositCreatesAndAccumulates(t *testing.T) {
	repo := newMockRepo()
	svc := New(repo)
	id := uuid.New()

	bal, err := svc.Apply(context.Background(), id, domain.OperationDeposit, 500)
	if err != nil || bal != 500 {
		t.Fatalf("deposit #1: bal=%d err=%v", bal, err)
	}
	bal, err = svc.Apply(context.Background(), id, domain.OperationDeposit, 250)
	if err != nil || bal != 750 {
		t.Fatalf("deposit #2: bal=%d err=%v", bal, err)
	}
}

func TestApply_WithdrawOK(t *testing.T) {
	repo := newMockRepo()
	id := uuid.New()
	repo.balances[id] = 1000
	svc := New(repo)

	bal, err := svc.Apply(context.Background(), id, domain.OperationWithdraw, 300)
	if err != nil || bal != 700 {
		t.Fatalf("withdraw: bal=%d err=%v", bal, err)
	}
}

func TestApply_WithdrawInsufficient(t *testing.T) {
	repo := newMockRepo()
	id := uuid.New()
	repo.balances[id] = 100
	svc := New(repo)

	_, err := svc.Apply(context.Background(), id, domain.OperationWithdraw, 500)
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}

func TestApply_WithdrawNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := New(repo)
	_, err := svc.Apply(context.Background(), uuid.New(), domain.OperationWithdraw, 100)
	if !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("expected ErrWalletNotFound, got %v", err)
	}
}

func TestApply_InvalidAmount(t *testing.T) {
	svc := New(newMockRepo())
	for _, a := range []int64{0, -1, -1000} {
		_, err := svc.Apply(context.Background(), uuid.New(), domain.OperationDeposit, a)
		if !errors.Is(err, domain.ErrInvalidAmount) {
			t.Fatalf("amount=%d: expected ErrInvalidAmount, got %v", a, err)
		}
	}
}

func TestApply_InvalidOperation(t *testing.T) {
	svc := New(newMockRepo())
	_, err := svc.Apply(context.Background(), uuid.New(), domain.OperationType("REFUND"), 100)
	if !errors.Is(err, domain.ErrInvalidOperation) {
		t.Fatalf("expected ErrInvalidOperation, got %v", err)
	}
}

func TestGetBalance(t *testing.T) {
	repo := newMockRepo()
	id := uuid.New()
	repo.balances[id] = 42
	svc := New(repo)
	bal, err := svc.GetBalance(context.Background(), id)
	if err != nil || bal != 42 {
		t.Fatalf("bal=%d err=%v", bal, err)
	}
}
