package main

import "fmt"

func main() {
	store := &AccountStore{}

	account, err := store.Add("John Doe", 1000)
	if err != nil {
		fmt.Println("Add error:", err)
		return
	}
	fmt.Println("Account:", account.ID(), account.Name, account.Balance())

	if err := store.Deposit(account.ID(), 100); err != nil {
		fmt.Println("Deposit error:", err)
		return
	}
	balance, err := store.GetBalance(account.ID())
	if err != nil {
		fmt.Println("GetBalance error:", err)
		return
	}
	fmt.Println("Balance after deposit:", balance)

	if err := store.Withdraw(account.ID(), 100); err != nil {
		fmt.Println("Withdraw error:", err)
		return
	}
	balance, err = store.GetBalance(account.ID())
	if err != nil {
		fmt.Println("GetBalance error:", err)
		return
	}
	fmt.Println("Balance after withdraw:", balance)

	if err := store.Withdraw(account.ID(), 2000); err != nil {
		fmt.Println("Withdraw error:", err)
	}
}
