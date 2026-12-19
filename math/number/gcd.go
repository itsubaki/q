package number

// GCD returns the greatest common divisor of a and b.
// Both a and b must be nonnegative.
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}

	return a
}
