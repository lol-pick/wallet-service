package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type WalletRepository interface {
	Deposit(ctx context.Context, walletID uuid.UUID, amount int64) (int64, error)
	Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) (int64, error)
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
}

type WalletService struct {
	repo WalletRepository
}

func New(repo WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) Apply(ctx context.Context, walletID uuid.UUID, op domain.OperationType, amount int64) (int64, error) {
	if !op.Valid() {
		return 0, fmt.Errorf("apply: %w: %q", domain.ErrInvalidOperation, op)
	}
	if amount <= 0 {
		return 0, fmt.Errorf("apply: %w: must be > 0", domain.ErrInvalidAmount)
	}

	switch op {
	case domain.OperationDeposit:
		return s.repo.Deposit(ctx, walletID, amount)
	case domain.OperationWithdraw:
		return s.repo.Withdraw(ctx, walletID, amount)
	}
	return 0, fmt.Errorf("apply: %w", domain.ErrInvalidOperation)
}

func (s *WalletService) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	return s.repo.GetBalance(ctx, walletID)
}
