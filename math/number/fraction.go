package number

import (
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
func Convergent(cfx []int) (int, int, float64) {
	n := len(cfx)
	if n == 0 {
		return 0, 1, 0.0
	}

	if n == 1 {
		return cfx[0], 1, float64(cfx[0])
	}

	p0, p1 := 1, cfx[0]
	q0, q1 := 0, 1

	for i := 1; i < n; i++ {
		p0, p1 = p1, cfx[i]*p1+p0
		q0, q1 = q1, cfx[i]*q1+q0
	}

	return p1, q1, float64(p1) / float64(q1)
}
