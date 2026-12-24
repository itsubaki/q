package number

import "math"

// FindOrder returns a convergent s/r and its decimal value such that a^r mod N = 1.
// The denominator r is positive. If no such convergent is found, it returns
// the last convergent representable with a positive denominator and false.
func FindOrder(a, N int, m float64, tol ...float64) (int, int, float64, bool) {
	c := ContinuedFraction(m, tol...)

	s, r, d := 0, 1, 0.0
	for i := range c {
		p, q, v := Convergent(c[:i+1])
		if q < 0 {
			// Keep the denominator positive without overflowing either integer.
			if p == math.MinInt || q == math.MinInt {
				break
			}

			p, q = -p, -q
		}

		s, r, d = p, q, v
		if ModExp(a, r, N) == 1 {
			return s, r, d, true
		}
	}

	return s, r, d, false
}
