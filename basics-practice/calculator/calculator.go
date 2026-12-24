package main

import (
	"errors"
	"fmt"
	"math"
)

type Calculator struct {
	history []string
}

func (c *Calculator) Add(nums ...float64) (float64, error) {
	return c.fold("Add", nums, func(a, b float64) (float64, error) {
		return a + b, nil
	})
}

func (c *Calculator) Sub(nums ...float64) (float64, error) {
	return c.fold("Sub", nums, func(a, b float64) (float64, error) {
		return a - b, nil
	})
}

func (c *Calculator) Mul(nums ...float64) (float64, error) {
	return c.fold("Mul", nums, func(a, b float64) (float64, error) {
		return a * b, nil
	})
}

func (c *Calculator) Div(nums ...float64) (float64, error) {
	return c.fold("Div", nums, func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, errors.New("division by zero")
		}
		return a / b, nil
	})
}

func (c *Calculator) Mod(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("modulo by zero")
	}
	result := math.Mod(a, b)
	c.record("Mod", []float64{a, b}, result)
	return result, nil
}

func (c *Calculator) Pow(base, exp float64) (float64, error) {
	// 循环实现只接受非负整数指数。
	if exp < 0 || exp != math.Trunc(exp) {
		return 0, errors.New("exponent must be a non-negative integer")
	}

	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	c.record("Pow", []float64{base, exp}, result)
	return result, nil
}

func (c *Calculator) History() []string {
	// 返回副本，避免调用方改到内部记录。
	out := make([]string, len(c.history))
	copy(out, c.history)
	return out
}

// 加减乘除都要「至少两个数、从左到右连算、成功才记历史」，所以抽成共用流程。
func (c *Calculator) fold(op string, nums []float64, fn func(a, b float64) (float64, error)) (float64, error) {
	if len(nums) < 2 {
		return 0, errors.New("need at least 2 numbers")
	}

	result := nums[0]
	for _, n := range nums[1:] {
		next, err := fn(result, n)
		if err != nil {
			return 0, err
		}
		result = next
	}
	c.record(op, nums, result)
	return result, nil
}

func (c *Calculator) record(op string, nums []float64, result float64) {
	c.history = append(c.history, fmt.Sprintf("%s%v = %v", op, nums, result))
}
