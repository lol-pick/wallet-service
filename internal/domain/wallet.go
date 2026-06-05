package domain

import "github.com/google/uuid"

type OperationType string

const (
	OperationDeposit  OperationType = "DEPOSIT"
	OperationWithdraw OperationType = "WITHDRAW"
)

func (o OperationType) Valid() bool {
	return o == OperationDeposit || o == OperationWithdraw
}

type Wallet struct {
	ID      uuid.UUID
	Balance int64
}
