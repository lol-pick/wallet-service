package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/lol-pick/wallet-service/internal/domain"
)

type fakeUC struct {
	applyResp    int64
	applyErr     error
	balanceResp  int64
	balanceErr   error
	lastApplyOp  domain.OperationType
	lastApplyAmt int64
	lastApplyID  uuid.UUID
}

func (f *fakeUC) Apply(_ context.Context, id uuid.UUID, op domain.OperationType, amount int64) (int64, error) {
	f.lastApplyID = id
	f.lastApplyOp = op
	f.lastApplyAmt = amount
	return f.applyResp, f.applyErr
}
func (f *fakeUC) GetBalance(_ context.Context, _ uuid.UUID) (int64, error) {
	return f.balanceResp, f.balanceErr
}

func newServer(uc WalletUseCase) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewRouter(NewHandler(uc, log), log)
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPostWallet_DepositOK(t *testing.T) {
	uc := &fakeUC{applyResp: 1500}
	srv := newServer(uc)
	id := uuid.New()
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"walletId": id, "operationType": "DEPOSIT", "amount": 1000,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp balanceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Balance != 1500 || resp.WalletID != id {
		t.Fatalf("wrong response: %+v", resp)
	}
	if uc.lastApplyOp != domain.OperationDeposit || uc.lastApplyAmt != 1000 {
		t.Fatalf("usecase not called correctly: %+v", uc)
	}
}

// Принимаем оба написания ключа: walletId и valletId (как в ТЗ).
func TestPostWallet_AcceptsValletIdAlias(t *testing.T) {
	uc := &fakeUC{applyResp: 100}
	srv := newServer(uc)
	id := uuid.New()
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"valletId": id, "operationType": "DEPOSIT", "amount": 100,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPostWallet_BadJSON(t *testing.T) {
	srv := newServer(&fakeUC{})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewBufferString("{not-json"))
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestPostWallet_InsufficientFunds_422(t *testing.T) {
	uc := &fakeUC{applyErr: domain.ErrInsufficientFunds}
	srv := newServer(uc)
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"walletId": uuid.New(), "operationType": "WITHDRAW", "amount": 100,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestPostWallet_WalletNotFound_404(t *testing.T) {
	uc := &fakeUC{applyErr: domain.ErrWalletNotFound}
	srv := newServer(uc)
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"walletId": uuid.New(), "operationType": "WITHDRAW", "amount": 100,
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestPostWallet_InvalidOperation_400(t *testing.T) {
	uc := &fakeUC{applyErr: domain.ErrInvalidOperation}
	srv := newServer(uc)
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"walletId": uuid.New(), "operationType": "REFUND", "amount": 100,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestPostWallet_InternalError_500(t *testing.T) {
	uc := &fakeUC{applyErr: errors.New("boom")}
	srv := newServer(uc)
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/wallet", map[string]any{
		"walletId": uuid.New(), "operationType": "DEPOSIT", "amount": 100,
	})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestGetBalance_OK(t *testing.T) {
	id := uuid.New()
	uc := &fakeUC{balanceResp: 777}
	srv := newServer(uc)
	rec := doJSON(t, srv, http.MethodGet, fmt.Sprintf("/api/v1/wallets/%s", id), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var resp balanceResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Balance != 777 || resp.WalletID != id {
		t.Fatalf("bad resp: %+v", resp)
	}
}

func TestGetBalance_BadUUID(t *testing.T) {
	srv := newServer(&fakeUC{})
	rec := doJSON(t, srv, http.MethodGet, "/api/v1/wallets/not-a-uuid", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	srv := newServer(&fakeUC{balanceErr: domain.ErrWalletNotFound})
	rec := doJSON(t, srv, http.MethodGet, "/api/v1/wallets/"+uuid.New().String(), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestHealth(t *testing.T) {
	srv := newServer(&fakeUC{})
	rec := doJSON(t, srv, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}
