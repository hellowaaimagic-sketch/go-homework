package main

import "fmt"

func main() {
	c := &Calculator{}

	sum, err := c.Add(1, 2, 3)
	if err != nil {
		fmt.Println("Add error:", err)
		return
	}
	fmt.Println("Add:", sum)

	diff, err := c.Sub(10, 3, 2)
	if err != nil {
		fmt.Println("Sub error:", err)
		return
	}
	fmt.Println("Sub:", diff)

	prod, err := c.Mul(2, 3, 4)
	if err != nil {
		fmt.Println("Mul error:", err)
		return
	}
	fmt.Println("Mul:", prod)

	quo, err := c.Div(100, 2, 5)
	if err != nil {
		fmt.Println("Div error:", err)
		return
	}
	fmt.Println("Div:", quo)

	rem, err := c.Mod(10, 3)
	if err != nil {
		fmt.Println("Mod error:", err)
		return
	}
	fmt.Println("Mod:", rem)

	pow, err := c.Pow(2, 3)
	if err != nil {
		fmt.Println("Pow error:", err)
		return
	}
	fmt.Println("Pow:", pow)

	if _, err := c.Div(8, 0); err != nil {
		fmt.Println("Div error:", err)
	}

	grouped, err := c.Eval("(1+2)*3")
	if err != nil {
		fmt.Println("Eval error:", err)
		return
	}
	fmt.Println("Eval:", grouped)

	fmt.Println("History:", c.History())
}
