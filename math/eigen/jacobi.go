package eigen

import (
	"errors"
	"math"
	"math/cmplx"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
)

var ErrNotConverged = errors.New("Jacobi method did not converge")

// Jacobi diagonalizes a Hermitian matrix using cyclic Jacobi rotations.
// It returns eigenvectors as columns and eigenvalues in ascending order.
// Each sweep visits every pair of indices once. Convergence requires
// ||offdiag(A)||_F <= atol + rtol * ||A||_F, using the original norm of A.
// The defaults are zero absolute tolerance and float64 machine epsilon
// for relative tolerance. One argument sets both, as in epsilon.Tol.
func Jacobi(a *matrix.Matrix, sweeps int, tol ...float64) (vectors *matrix.Matrix, lambdas *matrix.Matrix, err error) {
	var atol float64
	rtol := epsilon.MachineEpsilon
	if len(tol) > 0 {
		atol, rtol = epsilon.Tol(tol...)
	}

	n := a.Rows
	v, ak := matrix.Identity(n), a.Clone()

	// Scale the full norm to avoid overflow. With absolute tolerance alone,
	// scaling by a large diagonal entry can erase small off-diagonal entries.
	scale := 1.0
	if rtol != 0 {
		for _, z := range a.Data {
			scale = max(scale, math.Abs(real(z)), math.Abs(imag(z)))
		}
	}

	off := offDiagNorm(ak, scale)
	threshold := atol
	if rtol != 0 {
		norm := off
		for i := range n {
			norm = math.Hypot(norm, real(ak.At(i, i))/scale)
		}

		threshold = atol/scale + rtol*norm
	}

	for range sweeps {
		if off <= threshold {
			break
		}

		for p := range n - 1 {
			for q := p + 1; q < n; q++ {
				rotate(ak, v, p, q)
			}
		}

		off = offDiagNorm(ak, scale)
	}

	if off > threshold {
		return nil, nil, ErrNotConverged
	}

	d := matrix.ZeroLike(ak)
	for i := range n {
		d.Set(i, i, ak.At(i, i))
	}

	sort(v, d)
	return v, d, nil
}

func MustJacobi(a *matrix.Matrix, sweeps int, tol ...float64) (vectors *matrix.Matrix, lambdas *matrix.Matrix) {
	vectors, lambdas, err := Jacobi(a, sweeps, tol...)
	if err != nil {
		panic(err)
	}

	return vectors, lambdas
}

// offDiagNorm returns the Frobenius norm of both off-diagonal
// triangles divided by scale.
func offDiagNorm(a *matrix.Matrix, scale float64) float64 {
	var norm float64
	for i := range a.Rows {
		for j := i + 1; j < a.Cols; j++ {
			z := a.At(i, j)
			norm = math.Hypot(norm, math.Hypot(real(z)/scale, imag(z)/scale))
		}
	}

	return math.Sqrt2 * norm
}

func rotate(a, v *matrix.Matrix, p, q int) {
	z := a.At(p, q)
	if z == 0 {
		return
	}

	// Scale subnormal pivots before computing their phase and angle.
	// Multiplication by 2^52 makes even the smallest float64 normal.
	x, y := real(a.At(p, p)), real(a.At(q, q))
	mag := cmplx.Abs(z)
	scale := 1.0
	if mag < 0x1p-1022 {
		scale = 0x1p52
		z *= complex(scale, 0)
		mag = cmplx.Abs(z)
	}

	// Use the smaller rotation, with |tan(theta)| <= 1.
	delta := y/2 - x/2
	if scale > 1 {
		delta = (y - x) * (scale / 2)
	}

	// Keep the ratio at most 1 to avoid overflow in the quotient and sum.
	var t float64
	if math.Abs(delta) > mag {
		ratio := mag / math.Abs(delta)
		t = ratio / (1 + math.Hypot(1, ratio))
	} else {
		ratio := math.Abs(delta) / mag
		t = 1 / (ratio + math.Hypot(1, ratio))
	}

	if delta < 0 {
		t = -t
	}

	phase := z / complex(mag, 0)
	cos := complex(1/math.Sqrt(1+t*t), 0)
	sin := complex(t, 0) * cos * phase

	// construct the Givens rotation matrix.
	for i := range a.Rows {
		if i == p || i == q {
			continue
		}

		aip, aiq := a.At(i, p), a.At(i, q)
		a.Set(i, p, cos*aip-cmplx.Conj(sin)*aiq)
		a.Set(p, i, cmplx.Conj(a.At(i, p)))
		a.Set(i, q, sin*aip+cos*aiq)
		a.Set(q, i, cmplx.Conj(a.At(i, q)))
	}

	// update the diagonal elements.
	shift := t * mag / scale
	a.Set(p, p, complex(x-shift, 0))
	a.Set(q, q, complex(y+shift, 0))
	a.Set(p, q, 0)
	a.Set(q, p, 0)

	// update the eigenvector matrix.
	for i := range a.Rows {
		vip, viq := v.At(i, p), v.At(i, q)
		v.Set(i, p, cos*vip-cmplx.Conj(sin)*viq)
		v.Set(i, q, sin*vip+cos*viq)
	}
}

// Selection sort swaps at most n-1 whole eigenvector columns.
func sort(v, d *matrix.Matrix) {
	for i := range d.Rows {
		k := i
		for j := i + 1; j < d.Rows; j++ {
			if real(d.At(j, j)) < real(d.At(k, k)) {
				k = j
			}
		}

		if k == i {
			continue
		}

		x := d.At(i, i)
		d.Set(i, i, d.At(k, k))
		d.Set(k, k, x)
		for row := range v.Rows {
			r := v.Row(row)
			r[i], r[k] = r[k], r[i]
		}
	}
}
