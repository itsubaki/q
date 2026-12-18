package eigen_test

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"testing"

	"github.com/itsubaki/q/math/eigen"
	"github.com/itsubaki/q/math/matrix"
)

func Example_sqrt() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	v, d := eigen.MustJacobi(x, 10)
	d.Fdiag(func(v complex128) complex128 { return cmplx.Pow(v, 0.5) })

	sqrtx := matrix.MatMul(v, d, v.Dagger())
	for _, row := range sqrtx.Seq2() {
		fmt.Printf("%.3f\n", row)
	}

	sqrtx2 := matrix.MatMul(sqrtx, sqrtx)
	fmt.Println(sqrtx2.Equal(x))

	// Output:
	// [(0.500+0.500i) (0.500-0.500i)]
	// [(0.500-0.500i) (0.500+0.500i)]
	// true
}

func ExampleJacobi_notConverged() {
	a := matrix.New(
		[]complex128{2, 1 + 2i, -1i},
		[]complex128{1 - 2i, 3, 4 + 1i},
		[]complex128{1i, 4 - 1i, -1},
	)

	_, _, err := eigen.Jacobi(a, 1)
	fmt.Println(err)

	// Output:
	// Jacobi method did not converge
}

func TestJacobi(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, 1},
			),
		},
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
		},
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, -1},
			),
		},
		{
			in: matrix.New(
				[]complex128{1 / math.Sqrt2, 1 / math.Sqrt2},
				[]complex128{1 / math.Sqrt2, -1 / math.Sqrt2},
			),
		},
		{
			in: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
		},
		{
			in: matrix.New(
				[]complex128{2, 1 + 2i, -1i},
				[]complex128{1 - 2i, 3, 4 + 1i},
				[]complex128{1i, 4 - 1i, -1},
			),
		},
		{
			in: matrix.New(
				[]complex128{0, 0, 0, 1},
				[]complex128{0, 0, 1, 0},
				[]complex128{0, 1, 0, 0},
				[]complex128{1, 0, 0, 0},
			),
		},
		{
			in: matrix.New(
				[]complex128{1, 0, 0, 0},
				[]complex128{0, 1, 0, 0},
				[]complex128{0, 0, 0, 1},
				[]complex128{0, 0, 1, 0},
			),
		},
		{
			in: matrix.New(
				[]complex128{1e-9, 0},
				[]complex128{0, -1e-12},
			),
			want: matrix.New(
				[]complex128{-1e-12, 0},
				[]complex128{0, 1e-9},
			),
		},
		{
			in: matrix.New(
				[]complex128{1e-9, 0},
				[]complex128{0, 1},
			),
		},
	}

	for _, c := range cases {
		if !c.in.IsHermitian() {
			t.Errorf("input is not Hermitian")
		}

		v, d, err := eigen.Jacobi(c.in, 10)
		if err != nil {
			t.Fatal(err)
		}

		for i := 1; i < d.Rows; i++ {
			if real(d.At(i-1, i-1)) > real(d.At(i, i)) {
				t.Errorf("unsorted eigenvalues: %v", d)
			}
		}

		if !v.IsUnitary(1e-13) {
			t.Errorf("v * v^dagger does not equal I")
		}

		if !d.IsDiagonal() {
			t.Errorf("d is not diagonal")
		}

		if c.want != nil && !d.Equal(c.want, 0) {
			t.Errorf("got=%v, want=%v", d, c.want)
		}

		if !matrix.MatMul(v, d, v.Dagger()).Equal(c.in, 1e-13) {
			t.Errorf("v * d * v^dagger does not equal a")
		}
	}
}

func TestJacobi_convergence(t *testing.T) {
	cases := []struct {
		in     *matrix.Matrix
		sweeps int
		tol    []float64
		want   error
	}{
		{
			in: matrix.New(
				[]complex128{0, 1e-20i},
				[]complex128{-1e-20i, 0},
			),
			sweeps: 0,
			want:   eigen.ErrNotConverged,
		},
		{
			in: matrix.New(
				[]complex128{1, 1e-17},
				[]complex128{1e-17, 1},
			),
			sweeps: 0,
			want:   nil,
		},
		{
			in: matrix.New(
				[]complex128{0, 0.8},
				[]complex128{0.8, 0},
			),
			sweeps: 0,
			tol:    []float64{1, 0},
			want:   eigen.ErrNotConverged,
		},
		{
			in: matrix.New(
				[]complex128{1e6, 1},
				[]complex128{1, 1e6},
			),
			sweeps: 0,
			tol:    []float64{0, 2e-6},
			want:   nil,
		},
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			sweeps: 1,
			tol:    []float64{0},
			want:   nil,
		},
		{
			in: matrix.New(
				[]complex128{0, 1.4e308i},
				[]complex128{-1.4e308i, 0},
			),
			sweeps: 0,
			want:   eigen.ErrNotConverged,
		},
	}

	for _, c := range cases {
		if _, _, err := eigen.Jacobi(c.in, c.sweeps, c.tol...); err != c.want {
			t.Errorf("in=%v, tol=%v, got=%v, want=%v", c.in, c.tol, err, c.want)
		}
	}
}

func TestJacobi_mixedScales(t *testing.T) {
	cases := []struct {
		name    string
		tol     []float64
		wantErr error
		want    [3]complex128
	}{
		{
			name:    "zero tolerance",
			tol:     []float64{0},
			wantErr: eigen.ErrNotConverged,
			want:    [3]complex128{-1e-30, 1e-30, 1e300},
		},
		{
			name:    "off-diagonal norm exceeds absolute tolerance",
			tol:     []float64{1e-31, 0},
			wantErr: eigen.ErrNotConverged,
			want:    [3]complex128{-1e-30, 1e-30, 1e300},
		},
		{
			name:    "within absolute tolerance",
			tol:     []float64{2e-30, 0},
			wantErr: nil,
			want:    [3]complex128{0, 0, 1e300},
		},
		{
			name:    "within default relative tolerance",
			wantErr: nil,
			want:    [3]complex128{0, 0, 1e300},
		},
	}

	for _, c := range cases {
		a := matrix.New(
			[]complex128{1e300, 0, 0},
			[]complex128{0, 0, 1e-30},
			[]complex128{0, 1e-30, 0},
		)

		if _, _, err := eigen.Jacobi(a, 0, c.tol...); err != c.wantErr {
			t.Errorf("%s: before first sweep got=%v, want=%v", c.name, err, c.wantErr)
		}

		_, d, err := eigen.Jacobi(a, 1, c.tol...)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}

		for i, want := range c.want {
			if got := d.At(i, i); got != want {
				t.Errorf("%s: eigenvalue %d got=%v, want=%v", c.name, i, got, want)
			}
		}
	}
}

func TestJacobi_scale(t *testing.T) {
	cases := []struct {
		scale float64
		want  *matrix.Matrix
	}{
		{
			scale: 1e-200,
			want: matrix.New(
				[]complex128{-2, 0},
				[]complex128{0, 3},
			),
		},
		{
			scale: 1e200,
			want: matrix.New(
				[]complex128{-2, 0},
				[]complex128{0, 3},
			),
		},
	}

	for _, c := range cases {
		a := matrix.New(
			[]complex128{2, 2i},
			[]complex128{-2i, -1},
		)

		v, d := eigen.MustJacobi(a.Mul(complex(c.scale, 0)), 10)
		scaled := d.Mul(complex(1/c.scale, 0))

		if !scaled.Equal(c.want, 1e-14) {
			t.Errorf("scale=%v, got=%v, want=%v", c.scale, scaled, c.want)
		}

		if got := matrix.MatMul(v, scaled, v.Dagger()); !got.Equal(a, 1e-14) {
			t.Errorf("scale=%v, got=%v, want=%v", c.scale, got, a)
		}
	}
}

func TestJacobi_largeRatio(t *testing.T) {
	cases := []struct {
		name string
		want *matrix.Matrix
	}{
		{
			name: "denominator overflow",
			want: matrix.New(
				[]complex128{0, 0.3},
				[]complex128{0.3, 1e308},
			),
		},
		{
			name: "ratio overflow",
			want: matrix.New(
				[]complex128{1e308, 0.1i},
				[]complex128{-0.1i, 0},
			),
		},
	}

	for _, c := range cases {
		v, d := eigen.MustJacobi(c.want, 1, 0)

		if got := matrix.MatMul(v, d, v.Dagger()); !got.Equal(c.want, 1e-14) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestJacobi_subnormal(t *testing.T) {
	const x = math.SmallestNonzeroFloat64
	cases := []struct {
		in   *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			in: matrix.New(
				[]complex128{0, complex(x, x)},
				[]complex128{complex(x, -x), 0},
			),
			want: matrix.New(
				[]complex128{-x, 0},
				[]complex128{0, x},
			),
		},
		{
			in: matrix.New(
				[]complex128{0, complex(3*x, 4*x)},
				[]complex128{complex(3*x, -4*x), 0},
			),
			want: matrix.New(
				[]complex128{-5 * x, 0},
				[]complex128{0, 5 * x},
			),
		},
	}

	for _, c := range cases {
		v, d := eigen.MustJacobi(c.in, 10)

		if !v.IsUnitary(1e-14) {
			t.Errorf("non-unitary eigenvectors: %v", v)
		}

		if !d.Equal(c.want, 0) {
			t.Errorf("got=%v, want=%v", d, c.want)
		}
	}
}

func BenchmarkJacobi(b *testing.B) {
	for _, n := range []int{8, 16, 32, 64} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			r := rand.New(rand.NewPCG(1, 2))
			a := matrix.Zero(n, n)
			for i := range n {
				a.Set(i, i, complex(r.NormFloat64(), 0))
				for j := i + 1; j < n; j++ {
					z := complex(r.NormFloat64(), r.NormFloat64())
					a.Set(i, j, z)
					a.Set(j, i, cmplx.Conj(z))
				}
			}

			b.ResetTimer()
			for range b.N {
				if _, _, err := eigen.Jacobi(a, 100); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
