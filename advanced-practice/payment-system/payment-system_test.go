package main

import (
	"fmt"
	"math"
	"testing"
)

var (
	_ Payment = Alipay{}
	_ Payment = WeChatPay{}
	_ Payment = BankCard{}
)

func TestCheckoutPolymorphism(t *testing.T) {
	methods := []struct {
		payment Payment
		method  string
		amount  float64
	}{
		{payment: Alipay{}, method: "支付宝", amount: 100},
		{payment: WeChatPay{}, method: "微信", amount: 25.5},
		{payment: BankCard{}, method: "银行卡", amount: 999.99},
	}

	for _, tt := range methods {
		t.Run(tt.method, func(t *testing.T) {
			if got := tt.payment.Method(); got != tt.method {
				t.Fatalf("Method() = %q, want %q", got, tt.method)
			}
			receipt, err := Checkout(tt.payment, tt.amount)
			if err != nil {
				t.Fatalf("Checkout(%s, %v) unexpected error: %v", tt.method, tt.amount, err)
			}
			if receipt.Method != tt.method {
				t.Errorf("receipt.Method = %q, want %q", receipt.Method, tt.method)
			}
			if receipt.Amount != tt.amount {
				t.Errorf("receipt.Amount = %v, want %v", receipt.Amount, tt.amount)
			}
			if receipt.ID == "" {
				t.Error("receipt.ID = empty, want generated transaction ID")
			}
		})
	}
}

func TestCheckoutRejectsInvalidAmount(t *testing.T) {
	invalid := []struct {
		name   string
		amount float64
	}{
		{name: "zero", amount: 0},
		{name: "negative", amount: -10},
		{name: "NaN", amount: math.NaN()},
		{name: "positive infinity", amount: math.Inf(1)},
		{name: "negative infinity", amount: math.Inf(-1)},
	}

	for _, method := range []Payment{Alipay{}, WeChatPay{}, BankCard{}} {
		for _, tt := range invalid {
			t.Run(method.Method()+"/"+tt.name, func(t *testing.T) {
				receipt, err := method.Pay(tt.amount)
				if err == nil {
					t.Fatalf("Pay(%v) error = nil, want error", tt.amount)
				}
				if receipt != (Receipt{}) {
					t.Errorf("Pay(%v) receipt = %+v, want zero Receipt", tt.amount, receipt)
				}
			})
		}
	}
}

func TestCheckoutNilPayment(t *testing.T) {
	receipt, err := Checkout(nil, 100)
	if err == nil {
		t.Fatal("Checkout(nil, 100) error = nil, want error")
	}
	if receipt != (Receipt{}) {
		t.Errorf("Checkout(nil, 100) receipt = %+v, want zero Receipt", receipt)
	}
}

func TestCheckoutGeneratesUniqueIDs(t *testing.T) {
	first, err := Checkout(Alipay{}, 10)
	if err != nil {
		t.Fatalf("Checkout(Alipay, 10) unexpected error: %v", err)
	}
	if _, err := Checkout(WeChatPay{}, -1); err == nil {
		t.Fatal("Checkout(WeChatPay, -1) error = nil, want error")
	}
	second, err := Checkout(BankCard{}, 20)
	if err != nil {
		t.Fatalf("Checkout(BankCard, 20) unexpected error: %v", err)
	}

	// 支付失败不应占用交易号。
	var firstSeq, secondSeq uint64
	if _, err := fmt.Sscanf(first.ID, "TXN-%d", &firstSeq); err != nil {
		t.Fatalf("parse first ID %q: %v", first.ID, err)
	}
	if _, err := fmt.Sscanf(second.ID, "TXN-%d", &secondSeq); err != nil {
		t.Fatalf("parse second ID %q: %v", second.ID, err)
	}
	if secondSeq != firstSeq+1 {
		t.Errorf("transaction IDs = %q, %q, want consecutive IDs", first.ID, second.ID)
	}
}
