// Package svd computes singular value decompositions of complex matrices.
package svd

import (
	"errors"
	"math"
	"math/cmplx"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
)

// ErrNotConverged indicates that Jacobi rotations reached the sweep limit.
var ErrNotConverged = errors.New("Jacobi SVD did not converge")

func norm(v []complex128) float64 {
	var n float64
	for _, z := range v {
		n = math.Hypot(n, cmplx.Abs(z))
	}

	return n
}

func inner(x, y []complex128) complex128 {
	var z complex128
	for i := range x {
		z += cmplx.Conj(x[i]) * y[i]
	}

	return z
}

// factorQR computes X = Q R. Store the columns of Q and R† as slices.
// Pivot on the largest remaining norm, but test dependence relative to
// each column's original norm so rare states survive arbitrary rescaling.
func factorQR(x *matrix.Matrix) (q, r [][]complex128) {
	cols := make([][]complex128, x.Cols)
	size := make([]float64, x.Cols)
	cutoff := make([]float64, x.Cols)
	for j := range cols {
		cols[j] = make([]complex128, x.Rows)
		for i := range x.Rows {
			cols[j][i] = x.At(i, j)
		}

		size[j] = norm(cols[j])
		cutoff[j] = float64(x.Rows) * epsilon.MachineEpsilon * size[j]
	}

	for len(q) < x.Rows {
		pivot := -1
		for j, n := range size {
			if n > cutoff[j] && (pivot < 0 || n > size[pivot]) {
				pivot = j
			}
		}

		if pivot < 0 {
			break
		}

		v := cols[pivot]
		// Reorthogonalize against the entire basis before normalizing
		// a potentially tiny residual. Update the corresponding entries of R.
		for i, basis := range q {
			a := inner(basis, v)
			r[i][pivot] += cmplx.Conj(a)
			for k := range v {
				v[k] -= a * basis[k]
			}
		}

		size[pivot] = norm(v)
		if size[pivot] <= cutoff[pivot] {
			size[pivot] = 0
			continue
		}

		for i := range v {
			v[i] /= complex(size[pivot], 0)
		}

		row := make([]complex128, x.Cols)
		row[pivot] = complex(size[pivot], 0)
		size[pivot] = 0

		for j, w := range cols {
			if size[j] == 0 {
				continue
			}

			a := inner(v, w)
			row[j] = cmplx.Conj(a)
			for i := range w {
				w[i] -= a * v[i]
			}

			size[j] = norm(w)
			if size[j] <= cutoff[j] {
				size[j] = 0
			}
		}

		q = append(q, v)
		r = append(r, row)
	}

	return q, r
}

// Jacobi computes the compact SVD X ≈ U diag(s) V† without modifying X.
// For an m×n input of numerical rank k, U and V have dimensions m×k and
// n×k. The positive singular values are returned in descending order.
// QR discards residuals at most m times machine epsilon times the original
// column norm. Nearly dependent columns may therefore reduce the rank.
func Jacobi(x *matrix.Matrix, options ...JacobiOption) (*matrix.Matrix, []float64, *matrix.Matrix, error) {
	opts := DefaultJacobiOptions()
	for _, opt := range options {
		opt(&opts)
	}

	// One-sided Jacobi rotations orthogonalize the columns of R†.
	// Applying the same rotations to Q preserves X = Q R.
	q, r := factorQR(x)
	s := make([]float64, len(r))
	for i := range r {
		s[i] = norm(r[i])
	}

	atol := opts.ATol
	rtol := max(opts.RTol, float64(x.Cols)*epsilon.MachineEpsilon)

	for sweep := 0; ; sweep++ {
		var changed bool
		for i, a := range r {
			for j := i + 1; j < len(r); j++ {
				b := r[j]

				// Normalize before taking the inner product to avoid underflow.
				var z complex128
				for k := range a {
					z += cmplx.Conj(a[k]/complex(s[i], 0)) * (b[k] / complex(s[j], 0))
				}

				mag := cmplx.Abs(z)
				if mag <= rtol || (atol > 0 && mag*s[i]*s[j] <= atol*atol) {
					continue
				}

				if sweep >= opts.Sweeps {
					return nil, nil, nil, ErrNotConverged
				}

				ratio := min(s[i], s[j]) / max(s[i], s[j])
				off := ratio * mag
				delta := (1 - ratio) * (1 + ratio) / 2
				t := off / (delta + math.Hypot(delta, off))
				if s[i] > s[j] {
					t = -t
				}

				c := complex(1/math.Hypot(1, t), 0)
				sn := c * complex(t, 0) * (z / complex(mag, 0))

				rotatePair(a, b, c, sn)
				rotatePair(q[i], q[j], c, sn)

				s[i], s[j] = norm(a), norm(b)
				changed = true
			}
		}

		if !changed {
			break
		}
	}

	u, v := matrix.Zero(x.Rows, len(s)), matrix.Zero(x.Cols, len(s))
	for j := range s {
		largest := j
		for k := j + 1; k < len(s); k++ {
			if s[k] > s[largest] {
				largest = k
			}
		}

		s[j], s[largest] = s[largest], s[j]
		q[j], q[largest] = q[largest], q[j]
		r[j], r[largest] = r[largest], r[j]

		for i, z := range q[j] {
			u.Set(i, j, z)
		}

		for i, z := range r[j] {
			v.Set(i, j, z/complex(s[j], 0))
		}
	}

	return u, s, v, nil
}

func rotatePair(a, b []complex128, c, s complex128) {
	for i := range a {
		a[i], b[i] = c*a[i]-cmplx.Conj(s)*b[i], s*a[i]+c*b[i]
	}
}
