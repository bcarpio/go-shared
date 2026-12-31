// Package mathx provides shared math helpers (the PRODUCER package).
package mathx

import (
	"fmt"
	"strconv"
)

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Multiply returns the product of a and b.
func Multiply(a, b int) int {
	return a * b
}

func Divide(a, b int) int {
	if b == 0 {
		panic("divide by zero")
	}
	return a / b
}

func Parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %v", s, err)
	}
	return n, nil
}
