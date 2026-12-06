package number

// ModInverse returns x in [0, N) such that a*x mod N = 1.
// It returns false if N <= 1 or a and N are not coprime.
func ModInverse(a, N int) (int, bool) {
	if N <= 1 {
		return 0, false
	}

	a %= N
	if a < 0 {
		a += N
	}

	// Extended Euclidean algorithm, tracking the coefficient of a.
	r, nextR, nextT := N, a, 1
	var t int
	for nextR != 0 {
		quotient := r / nextR
		r, nextR = nextR, r-quotient*nextR
		t, nextT = nextT, t-quotient*nextT
	}

	if r != 1 {
		return 0, false
	}

	if t < 0 {
		t += N
	}

	return t, true
}

// ModExp returns a^r mod N.
func ModExp(a, r, N int) int {
	if a == 0 || N == 1 {
		return 0
	}

	// exponentiation by squaring
	p := 1
	for r > 0 {
		if r&1 == 1 {
			p = (p * a) % N
		}

		a = (a * a) % N
		r >>= 1
	}

	return p
}

// ModExp2 returns a^(2^j) mod N.
func ModExp2(a, j, N int) int {
	if a == 0 {
		return 0
	}

	p := a % N
	for range j {
		p = (p * p) % N
	}

	return p
}
