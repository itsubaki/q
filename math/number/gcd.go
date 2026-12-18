package number

// GCD returns the greatest common divisor of a and b.
// It requires a >= 0 and b >= 0.
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}

	return a
}
