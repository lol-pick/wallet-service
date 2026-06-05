package domain

import "testing"

func TestOperationType_Valid(t *testing.T) {
	tests := []struct {
		in    OperationType
		valid bool
	}{
		{OperationDeposit, true},
		{OperationWithdraw, true},
		{OperationType("deposit"), false},
		{OperationType(""), false},
		{OperationType("REFUND"), false},
	}
	for _, tt := range tests {
		if got := tt.in.Valid(); got != tt.valid {
			t.Errorf("Valid(%q) = %v, want %v", tt.in, got, tt.valid)
		}
	}
}
