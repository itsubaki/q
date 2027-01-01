package svd_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/svd"
)

func ExampleJacobi() {
	x := matrix.New(
		[]complex128{0, 3i, 0},
		[]complex128{2, 0, 0},
	)

	u, s, v, err := svd.Jacobi(x)
	if err != nil {
		panic(err)
	}

	fmt.Println(s)

	d := matrix.Zero(len(s), len(s))
	for i, z := range s {
		d.Set(i, i, complex(z, 0))
	}

	fmt.Println(matrix.MatMul(u, d, v.Dagger()).Equal(x))

	// Output:
	// [3 2]
	// true
}

func TestJacobi(t *testing.T) {
	type want struct {
		rank   int
		values []float64
	}

	cases := []struct {
		name   string
		x      *matrix.Matrix
		random bool
		want   want
	}{
		{
			name: "empty",
			x:    matrix.Zero(0, 0),
			want: want{
				rank: 0,
			},
		},
		{
			name: "no rows",
			x:    matrix.Zero(0, 4),
			want: want{
				rank: 0,
			},
		},
		{
			name: "no columns",
			x:    matrix.Zero(4, 0),
			want: want{
				rank: 0,
			},
		},
		{
			name: "zero matrix",
			x:    matrix.Zero(3, 4),
			want: want{
				rank: 0,
			},
		},
		{
			name: "dependent complex columns",
			x: matrix.New(
				[]complex128{1, 2i, 0},
				[]complex128{1i, -2, 0},
			),
			want: want{
				rank: 1,
			},
		},
		{
			name: "widely scaled columns",
			x: matrix.New(
				[]complex128{1e-150, 0},
				[]complex128{0, 1e150},
			),
			want: want{
				rank:   2,
				values: []float64{1e150, 1e-150},
			},
		},
		{
			name:   "complex 4x2",
			random: true,
			x:      matrix.Zero(4, 2),
			want: want{
				rank: 2,
			},
		},
		{
			name:   "complex 4x8",
			random: true,
			x:      matrix.Zero(4, 8),
			want: want{
				rank: 4,
			},
		},
		{
			name:   "complex 16x16",
			random: true,
			x:      matrix.Zero(16, 16),
			want: want{
				rank: 16,
			},
		},
		{
			name:   "complex 32x12",
			random: true,
			x:      matrix.Zero(32, 12),
			want: want{
				rank: 12,
			},
		},
	}

	// Populate each full-rank sample independently of the order of cases.
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			x := c.x
			if c.random {
				rng := rand.New(rand.NewPCG(96, 1))
				for i := range x.Data {
					x.Data[i] = complex(rng.Float64()-.5, rng.Float64()-.5)
				}
			}

			original := x.Clone()

			u, s, v, err := svd.Jacobi(x)
			if err != nil {
				t.Fatalf("Jacobi: %v", err)
			}

			if !x.Equal(original, 0) {
				t.Error("Jacobi modified its input")
			}

			rank := c.want.rank
			if len(s) != rank || u.Rows != x.Rows || v.Rows != x.Cols || u.Cols != rank || v.Cols != rank {
				t.Fatalf("Jacobi: got U %dx%d, %d values, V %dx%d, want U %dx%d, %d values, V %dx%d", u.Rows, u.Cols, len(s), v.Rows, v.Cols, x.Rows, rank, rank, x.Cols, rank)
			}

			if c.want.values != nil && !slices.Equal(s, c.want.values) {
				t.Errorf("Jacobi: got singular values %v, want %v", s, c.want.values)
			}

			identity := matrix.Identity(rank)
			if got := matrix.MatMul(u.Dagger(), u); !got.Equal(identity, 1e-13) {
				t.Errorf("Jacobi: U†U = %v, want identity", got)
			}

			if got := matrix.MatMul(v.Dagger(), v); !got.Equal(identity, 1e-13) {
				t.Errorf("Jacobi: V†V = %v, want identity", got)
			}

			d := matrix.Zero(rank, rank)
			for i, z := range s {
				if !(z > 0) || (i > 0 && z > s[i-1]) {
					t.Fatalf("Jacobi: got %v, want positive singular values in descending order", s)
				}

				d.Set(i, i, complex(z, 0))
			}

			if got := matrix.MatMul(u, d, v.Dagger()); !got.Equal(original, 1e-13) {
				t.Errorf("Jacobi: U diag(s) V† = %v, want %v", got, original)
			}
		})
	}
}

func TestJacobi_convergence(t *testing.T) {
	cases := []struct {
		name    string
		options []svd.JacobiOption
		want    error
	}{
		{
			name: "default options",
			want: nil,
		},
		{
			name:    "sweep limit reached",
			options: []svd.JacobiOption{svd.WithSweeps(0)},
			want:    svd.ErrNotConverged,
		},
		{
			name: "one sweep with default tolerances",
			options: []svd.JacobiOption{
				svd.WithSweeps(1),
				svd.WithTolerances(),
			},
			want: nil,
		},
		{
			name: "initial columns within relative tolerance",
			options: []svd.JacobiOption{
				svd.WithSweeps(0),
				svd.WithTolerances(0, 1),
			},
			want: nil,
		},
		{
			name: "initial columns within shared tolerance",
			options: []svd.JacobiOption{
				svd.WithSweeps(0),
				svd.WithTolerances(2),
			},
			want: nil,
		},
	}

	for _, c := range cases {
		x := matrix.New(
			[]complex128{1, 1},
			[]complex128{0, 1},
		)

		_, _, _, err := svd.Jacobi(x, c.options...)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: Jacobi: got %v, want %v", c.name, err, c.want)
		}
	}
}
