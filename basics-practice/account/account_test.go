package main

import "testing"

func openAccount(t *testing.T, store *AccountStore, name string, initial float64) Account {
	t.Helper()
	acc, err := store.Add(name, initial)
	if err != nil {
		t.Fatalf("Add(%q, %v) unexpected error: %v", name, initial, err)
	}
	return acc
}

func TestAccountStoreAdd(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		initial float64
		wantErr bool
	}{
		{name: "zero initial balance", owner: "Alice", initial: 0},
		{name: "positive initial balance", owner: "Bob", initial: 100},
		{name: "negative initial balance", owner: "Carol", initial: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &AccountStore{}
			acc, err := store.Add(tt.owner, tt.initial)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Add(%q, %v) error = %v, wantErr %v", tt.owner, tt.initial, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if acc.ID() == "" {
				t.Fatalf("Add(%q, %v) ID = %q, want generated ID", tt.owner, tt.initial, acc.ID())
			}
			if acc.Balance() != tt.initial {
				t.Errorf("Add(%q, %v) balance = %v, want %v", tt.owner, tt.initial, acc.Balance(), tt.initial)
			}
		})
	}
}

func TestAccountStoreAddAssignsUniqueIDs(t *testing.T) {
	store := &AccountStore{}

	alice := openAccount(t, store, "Alice", 100)
	bob := openAccount(t, store, "Bob", 0)

	if alice.ID() == bob.ID() {
		t.Fatalf("Add() IDs = %q, %q, want unique IDs", alice.ID(), bob.ID())
	}

	got, err := store.GetBalance(alice.ID())
	if err != nil {
		t.Fatalf("GetBalance(%s) unexpected error: %v", alice.ID(), err)
	}
	if got != 100 {
		t.Errorf("GetBalance(%s) = %v, want 100", alice.ID(), got)
	}
}

func TestAccountStoreAddRejectsNegativeBalance(t *testing.T) {
	store := &AccountStore{}
	if _, err := store.Add("Carol", -1); err == nil {
		t.Fatal("Add(Carol, -1) error = nil, want error")
	}

	got := openAccount(t, store, "Alice", 100)
	if got.ID() != "1" {
		// 开户失败时不占用 ID。
		t.Errorf("Add() after rejected open ID = %q, want 1", got.ID())
	}
}

func TestAccountStoreDepositAndWithdraw(t *testing.T) {
	store := &AccountStore{}
	acc := openAccount(t, store, "Alice", 100)

	if err := store.Deposit(acc.ID(), 50); err != nil {
		t.Fatalf("Deposit(50) unexpected error: %v", err)
	}
	if got, err := store.GetBalance(acc.ID()); err != nil {
		t.Fatalf("GetBalance(%s) unexpected error: %v", acc.ID(), err)
	} else if got != 150 {
		t.Errorf("GetBalance(%s) after Deposit(50) = %v, want 150", acc.ID(), got)
	}

	if err := store.Withdraw(acc.ID(), 30); err != nil {
		t.Fatalf("Withdraw(30) unexpected error: %v", err)
	}
	if got, err := store.GetBalance(acc.ID()); err != nil {
		t.Fatalf("GetBalance(%s) unexpected error: %v", acc.ID(), err)
	} else if got != 120 {
		t.Errorf("GetBalance(%s) after Withdraw(30) = %v, want 120", acc.ID(), got)
	}
}

func TestAccountStoreRejectsInvalidAmount(t *testing.T) {
	store := &AccountStore{}
	acc := openAccount(t, store, "Alice", 100)

	tests := []struct {
		name string
		run  func() error
	}{
		{name: "deposit zero", run: func() error { return store.Deposit(acc.ID(), 0) }},
		{name: "deposit negative", run: func() error { return store.Deposit(acc.ID(), -10) }},
		{name: "withdraw zero", run: func() error { return store.Withdraw(acc.ID(), 0) }},
		{name: "withdraw negative", run: func() error { return store.Withdraw(acc.ID(), -10) }},
		{name: "insufficient balance", run: func() error { return store.Withdraw(acc.ID(), 150) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Errorf("%s: error = nil, want error", tt.name)
			}
			got, err := store.GetBalance(acc.ID())
			if err != nil {
				t.Fatalf("GetBalance(%s) unexpected error: %v", acc.ID(), err)
			}
			if got != 100 {
				// 失败时余额保持不变。
				t.Errorf("%s: balance = %v, want 100", tt.name, got)
			}
		})
	}
}

func TestAccountStoreMissingAccount(t *testing.T) {
	store := &AccountStore{}

	if err := store.Deposit("9", 10); err == nil {
		t.Error("Deposit(9) error = nil, want not found")
	}
	if err := store.Withdraw("9", 10); err == nil {
		t.Error("Withdraw(9) error = nil, want not found")
	}
	if _, err := store.GetBalance("9"); err == nil {
		t.Error("GetBalance(9) error = nil, want not found")
	}
}
