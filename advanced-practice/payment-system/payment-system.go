// 接口练习：
// 实现一个支付系统
// 支持多种支付方式（支付宝、微信、银行卡）
// 使用接口实现多态
package main

import (
	"errors"
	"fmt"
	"math"
	"sync/atomic"
)

type Payment interface {
	Method() string
	Pay(amount float64) (Receipt, error)
}

type Receipt struct {
	Method string
	Amount float64
	ID     string
}

type Alipay struct{}

func (Alipay) Method() string { return "支付宝" }

func (p Alipay) Pay(amount float64) (Receipt, error) {
	return pay(p.Method(), amount)
}

type WeChatPay struct{}

func (WeChatPay) Method() string { return "微信" }

func (p WeChatPay) Pay(amount float64) (Receipt, error) {
	return pay(p.Method(), amount)
}

type BankCard struct{}

func (BankCard) Method() string { return "银行卡" }

func (p BankCard) Pay(amount float64) (Receipt, error) {
	return pay(p.Method(), amount)
}

var nextPaymentID uint64

func pay(method string, amount float64) (Receipt, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return Receipt{}, fmt.Errorf("支付金额必须为正数: %v", amount)
	}
	return Receipt{
		Method: method,
		Amount: amount,
		ID:     fmt.Sprintf("TXN-%06d", atomic.AddUint64(&nextPaymentID, 1)),
	}, nil
}

func Checkout(method Payment, amount float64) (Receipt, error) {
	if method == nil {
		return Receipt{}, errors.New("未选择支付方式")
	}
	return method.Pay(amount)
}

func main() {
	methods := []Payment{Alipay{}, WeChatPay{}, BankCard{}}
	for _, method := range methods {
		receipt, err := Checkout(method, 100)
		if err != nil {
			fmt.Println("支付失败:", err)
			continue
		}
		fmt.Printf("%s支付成功: %.2f 元, 交易号 %s\n", receipt.Method, receipt.Amount, receipt.ID)
	}
}
