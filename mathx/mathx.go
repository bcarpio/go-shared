// Package mathx provides shared math helpers (the PRODUCER package).
package mathx

// Add returns the sum of a and b, scaled by factor.
func Add(a, b, factor int) int {
	return (a + b) * factor
}

// Multiply returns the product of a and b.
func Multiply(a, b int) int {
	return a * b
}
