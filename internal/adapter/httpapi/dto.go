package httpapi

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/google/uuid"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type walletOperationRequest struct {
	WalletID      uuid.UUID            `json:"walletId"`
	OperationType domain.OperationType `json:"operationType"`
	Amount        int64                `json:"amount"`
}

type rawRequest struct {
	WalletID      *uuid.UUID            `json:"walletId,omitempty"`
	WalletIDAlt   *uuid.UUID            `json:"valletId,omitempty"`
	OperationType *domain.OperationType `json:"operationType,omitempty"`
	Amount        *int64                `json:"amount,omitempty"`
}

func decodeOperationRequest(body io.Reader) (walletOperationRequest, error) {
	var raw rawRequest
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return walletOperationRequest{}, err
	}

	var req walletOperationRequest
	switch {
	case raw.WalletID != nil:
		req.WalletID = *raw.WalletID
	case raw.WalletIDAlt != nil:
		req.WalletID = *raw.WalletIDAlt
	default:
		return walletOperationRequest{}, errors.New("walletId is required")
	}

	if raw.OperationType == nil {
		return walletOperationRequest{}, errors.New("operationType is required")
	}
	req.OperationType = *raw.OperationType

	if raw.Amount == nil {
		return walletOperationRequest{}, errors.New("amount is required")
	}
	req.Amount = *raw.Amount

	return req, nil
}

type balanceResponse struct {
	WalletID uuid.UUID `json:"walletId"`
	Balance  int64     `json:"balance"`
}

type errorResponse struct {
	Error string `json:"error"`
}
