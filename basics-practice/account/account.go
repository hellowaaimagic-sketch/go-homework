package main

import (
	"errors"
	"fmt"
	"strconv"
)

type Account struct {
	id      string
	Name    string
	balance float64
}

func (a Account) ID() string {
	return a.id
}

func (a Account) Balance() float64 {
	return a.balance
}

type AccountStore struct {
	accounts []Account
	nextID   int
}

func (s *AccountStore) Add(name string, initial float64) (Account, error) {
	if initial < 0 {
		return Account{}, errors.New("initial balance cannot be negative")
	}
	s.nextID++
	a := Account{
		id:      strconv.Itoa(s.nextID),
		Name:    name,
		balance: initial,
	}
	s.accounts = append(s.accounts, a)
	return a, nil
}

func (s *AccountStore) Deposit(id string, amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be positive")
	}
	a, i := s.find(id)
	if i < 0 {
		return fmt.Errorf("account %s not found", id)
	}
	a.balance += amount
	s.accounts[i] = a
	return nil
}

func (s *AccountStore) Withdraw(id string, amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be positive")
	}
	a, i := s.find(id)
	if i < 0 {
		return fmt.Errorf("account %s not found", id)
	}
	if a.balance < amount {
		return fmt.Errorf("account %s balance is not enough", id)
	}
	a.balance -= amount
	s.accounts[i] = a
	return nil
}

func (s *AccountStore) GetBalance(id string) (float64, error) {
	a, i := s.find(id)
	if i < 0 {
		return 0, fmt.Errorf("account %s not found", id)
	}
	return a.balance, nil
}

func (s *AccountStore) find(id string) (Account, int) {
	for i, a := range s.accounts {
		if a.id == id {
			return a, i
		}
	}
	return Account{}, -1
}
