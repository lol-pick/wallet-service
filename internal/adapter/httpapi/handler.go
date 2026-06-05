package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type WalletUseCase interface {
	Apply(ctx context.Context, walletID uuid.UUID, op domain.OperationType, amount int64) (int64, error)
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
}

type Handler struct {
	uc  WalletUseCase
	log *slog.Logger
}

func NewHandler(uc WalletUseCase, log *slog.Logger) *Handler {
	return &Handler{uc: uc, log: log}
}

func (h *Handler) PostWalletOperation(w http.ResponseWriter, r *http.Request) {
	req, err := decodeOperationRequest(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	balance, err := h.uc.Apply(r.Context(), req.WalletID, req.OperationType, req.Amount)
	if err != nil {
		writeDomainError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, balanceResponse{WalletID: req.WalletID, Balance: balance})
}

func (h *Handler) GetWalletBalance(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "walletId")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid walletId")
		return
	}
	balance, err := h.uc.GetBalance(r.Context(), id)
	if err != nil {
		writeDomainError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, balanceResponse{WalletID: id, Balance: balance})
}

func writeDomainError(w http.ResponseWriter, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, domain.ErrWalletNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrInsufficientFunds):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidOperation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		log.Error("internal error", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
