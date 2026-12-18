package number

import (
	"math"
	"math/big"

	"github.com/itsubaki/q/math/epsilon"
)

// ContinuedFraction returns the continued fraction of x.
// It requires a finite x and coefficients that fit in an int.
// The tolerances determine when the fractional part is treated as zero.
func ContinuedFraction(x float64, tol ...float64) []int {
	if epsilon.IsZeroF64(x, tol...) {
		return []int{0}
	}

	// Use exact remainders so their magnitudes strictly decrease.
	r := new(big.Rat).SetFloat64(x)
	n, d := r.Num(), r.Denom()
	rem := new(big.Int)

	var cf []int
	var q big.Int
	var part big.Rat
	for {
		q.QuoRem(n, d, rem)
		cf = append(cf, int(q.Int64()))
		if rem.Sign() == 0 {
			break
		}

		if frac, _ := part.SetFrac(rem, d).Float64(); epsilon.IsZeroF64(frac, tol...) {
			break
		}

		n, d, rem = d, rem, n
	}

	return cf
}

// Convergent returns the convergent of a continued fraction.
// If the next numerator or denominator would overflow int, it returns
// the previous convergent and its floating-point value.
func Convergent(cfx []int) (int, int, float64) {
	n := len(cfx)
	if n == 0 {
		return 0, 1, 0.0
	}

	if n == 1 {
		return cfx[0], 1, float64(cfx[0])
	}

	lo, hi := big.NewInt(math.MinInt), big.NewInt(math.MaxInt)
	p0, p1 := big.NewInt(1), big.NewInt(int64(cfx[0]))
	q0, q1 := big.NewInt(0), big.NewInt(1)
	var a, product big.Int
	for _, c := range cfx[1:] {
		a.SetInt64(int64(c))
		p0.Add(p0, product.Mul(&a, p1))
		q0.Add(q0, product.Mul(&a, q1))
		if p0.Cmp(lo) < 0 || p0.Cmp(hi) > 0 || q0.Cmp(lo) < 0 || q0.Cmp(hi) > 0 {
			break
		}

		p0, p1 = p1, p0
		q0, q1 = q1, q0
	}

	p, q := int(p1.Int64()), int(q1.Int64())
	return p, q, float64(p) / float64(q)
}
