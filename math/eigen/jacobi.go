package eigen

import (
	"errors"
	"math"
	"math/cmplx"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
)

var ErrNotConverged = errors.New("Jacobi method did not converge")

// Jacobi returns the eigenvectors and eigenvalues of a matrix using the Jacobi method.
// The input matrix a must be Hermitian.
// tol controls convergence of off-diagonal entries. Eigenvalues are not rounded to zero.
// sweeps limits the number of sweeps, each allowing n*(n-1)/2 rotations.
func Jacobi(a *matrix.Matrix, sweeps int, tol ...float64) (vectors *matrix.Matrix, lambdas *matrix.Matrix, err error) {
	n := a.Rows
	v, ak := matrix.Identity(n), a.Clone()

	for range sweeps * (n * (n - 1) / 2) {
		var max float64
		var p, q int

		// find the largest off-diagonal element in ak.
		for i := range n - 1 {
			for j := i + 1; j < n; j++ {
				val := cmplx.Abs(ak.At(i, j))
				if val > max {
					max, p, q = val, i, j
				}
			}
		}

		if epsilon.IsZeroF64(max, tol...) {
			break
		}

		// Use the smaller rotation, with |tan(theta)| <= 1.
		a, b := real(ak.At(p, p)), real(ak.At(q, q))
		delta := b/2 - a/2
		ratio := math.Abs(delta) / max
		t := 1 / (ratio + math.Hypot(1, ratio))
		if delta < 0 {
			t = -t
		}

		phase := ak.At(p, q) / complex(max, 0)
		cos := complex(1/math.Sqrt(1+t*t), 0)
		sin := complex(t, 0) * cos * phase

		// construct the Givens rotation matrix.
		for i := range n {
			if i == p || i == q {
				continue
			}

			aip, aiq := ak.At(i, p), ak.At(i, q)
			ak.Set(i, p, cos*aip-cmplx.Conj(sin)*aiq)
			ak.Set(p, i, cmplx.Conj(ak.At(i, p)))
			ak.Set(i, q, sin*aip+cos*aiq)
			ak.Set(q, i, cmplx.Conj(ak.At(i, q)))
		}

		// update the diagonal elements.
		ak.Set(p, p, complex(a-t*max, 0))
		ak.Set(q, q, complex(b+t*max, 0))
		ak.Set(p, q, 0)
		ak.Set(q, p, 0)

		// update the eigenvector matrix.
		for i := range n {
			vip, viq := v.At(i, p), v.At(i, q)
			v.Set(i, p, cos*vip-cmplx.Conj(sin)*viq)
			v.Set(i, q, sin*vip+cos*viq)
		}
	}

	if !ak.IsDiagonal(tol...) {
		return nil, nil, ErrNotConverged
	}

	// construct the diagonal matrix of eigenvalues.
	d := matrix.ZeroLike(ak)
	for i := range n {
		d.Set(i, i, ak.At(i, i))
	}

	return v, d, nil
}

func MustJacobi(a *matrix.Matrix, sweeps int, tol ...float64) (vectors *matrix.Matrix, lambdas *matrix.Matrix) {
	vectors, lambdas, err := Jacobi(a, sweeps, tol...)
	if err != nil {
		panic(err)
	}

	return vectors, lambdas
}
