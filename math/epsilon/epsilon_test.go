package epsilon_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/itsubaki/q/math/epsilon"
)

func ExampleIsZero() {
	fmt.Println(epsilon.IsZero(complex(1e-13, 1e-13)))

	// Output:
	// true
}

func ExampleIsZeroF64() {
	fmt.Println(epsilon.IsZeroF64(1e-13))

	// Output:
	// true
}

func ExampleIsOneF64() {
	fmt.Println(epsilon.IsOneF64(1.00000001))

	// Output:
	// true
}

func ExampleIsClose() {
	fmt.Println(epsilon.IsClose(1+1i, 1+1.0001i, 1e-3))

	// Output:
	// true
}

func ExampleIsCloseF64() {
	fmt.Println(epsilon.IsCloseF64(1, 1.0001, 1e-3))

	// Output:
	// true
}

func TestTol(t *testing.T) {
	cases := []struct {
		name string
		in   []float64
		want []float64
	}{
		{
			name: "default tolerances",
			want: []float64{1e-8, 1e-5},
		},
		{
			name: "single tolerance",
			in:   []float64{1e-3},
			want: []float64{1e-3, 1e-3},
		},
		{
			name: "absolute and relative tolerances",
			in:   []float64{1e-3, 1e-5},
			want: []float64{1e-3, 1e-5},
		},
	}

	for _, c := range cases {
		if got0, got1 := epsilon.Tol(c.in...); got0 != c.want[0] || got1 != c.want[1] {
			t.Errorf("%s: got=%v,%v want=%v,%v", c.name, got0, got1, c.want[0], c.want[1])
		}
	}
}

func TestIsClose_nonFinite(t *testing.T) {
	cases := []struct {
		name string
		a    float64
		b    float64
		want bool
	}{
		{
			name: "positive infinity and zero",
			a:    math.Inf(1),
			b:    0,
			want: false,
		},
		{
			name: "finite and negative infinity",
			a:    1,
			b:    math.Inf(-1),
			want: false,
		},
		{
			name: "opposite infinities",
			a:    math.Inf(1),
			b:    math.Inf(-1),
			want: false,
		},
		{
			name: "equal infinities",
			a:    math.Inf(1),
			b:    math.Inf(1),
			want: true,
		},
		{
			name: "two NaNs",
			a:    math.NaN(),
			b:    math.NaN(),
			want: false,
		},
	}

	for _, c := range cases {
		if got := epsilon.IsCloseF64(c.a, c.b); got != c.want {
			t.Errorf("%s: IsCloseF64(%v, %v)=%v, want=%v", c.name, c.a, c.b, got, c.want)
		}

		if got := epsilon.IsClose(complex(0, c.a), complex(0, c.b)); got != c.want {
			t.Errorf("%s: IsClose(%vi, %vi)=%v, want=%v", c.name, c.a, c.b, got, c.want)
		}
	}
}

func TestIsClose(t *testing.T) {
	cases := []struct {
		name string
		a    complex128
		b    complex128
		tol  []float64
		want bool
	}{
		{
			name: "equal values",
			a:    1 + 1i,
			b:    1 + 1i,
			want: true,
		},
		{
			name: "within default tolerance",
			a:    1 + 1i,
			b:    1 + 1.00000001i,
			want: true,
		},
		{
			name: "outside default tolerance",
			a:    1 + 1i,
			b:    1 + 1.1i,
			want: false,
		},
		{
			name: "custom tolerance",
			a:    1 + 1i,
			b:    1 + 1.0001i,
			tol:  []float64{1e-3},
			want: true,
		},
		{
			name: "overflowing magnitude and zero",
			a:    complex(math.MaxFloat64, math.MaxFloat64),
			b:    0,
			want: false,
		},
		{
			name: "equal values with zero tolerance",
			a:    complex(math.MaxFloat64, math.MaxFloat64),
			b:    complex(math.MaxFloat64, math.MaxFloat64),
			tol:  []float64{0},
			want: true,
		},
		{
			name: "overflowing magnitude with finite difference",
			a:    complex(math.MaxFloat64, math.MaxFloat64),
			b:    complex(math.MaxFloat64, math.MaxFloat64) / 2,
			want: false,
		},
		{
			name: "opposite values outside relative tolerance",
			a:    complex(math.MaxFloat64, math.MaxFloat64),
			b:    -complex(math.MaxFloat64, math.MaxFloat64),
			tol:  []float64{0, 1.5},
			want: false,
		},
		{
			name: "opposite values at relative tolerance",
			a:    complex(math.MaxFloat64, math.MaxFloat64),
			b:    -complex(math.MaxFloat64, math.MaxFloat64),
			tol:  []float64{0, 2},
			want: true,
		},
		{
			name: "difference exceeds combined tolerance",
			a:    math.MaxFloat64,
			b:    -math.MaxFloat64,
			tol:  []float64{math.MaxFloat64, 0.5},
			want: false,
		},
	}

	for _, c := range cases {
		if got := epsilon.IsClose(c.a, c.b, c.tol...); got != c.want {
			t.Errorf("%s: IsClose(%v, %v, %v)=%v, want=%v", c.name, c.a, c.b, c.tol, got, c.want)
		}
	}
}

func TestIsCloseF64(t *testing.T) {
	cases := []struct {
		name string
		a    float64
		b    float64
		tol  []float64
		want bool
	}{
		{
			name: "equal values",
			a:    1.0,
			b:    1.0,
			want: true,
		},
		{
			name: "within default tolerance",
			a:    1.0,
			b:    1.00000001,
			want: true,
		},
		{
			name: "outside default tolerance",
			a:    1.0,
			b:    1.1,
			want: false,
		},
		{
			name: "custom tolerance",
			a:    1.0,
			b:    1.0001,
			tol:  []float64{1e-3},
			want: true,
		},
		{
			name: "opposite values outside relative tolerance",
			a:    math.MaxFloat64,
			b:    -math.MaxFloat64,
			tol:  []float64{0, 1.5},
			want: false,
		},
		{
			name: "opposite values at relative tolerance",
			a:    math.MaxFloat64,
			b:    -math.MaxFloat64,
			tol:  []float64{0, 2},
			want: true,
		},
		{
			name: "difference exceeds combined tolerance",
			a:    math.MaxFloat64,
			b:    -math.MaxFloat64,
			tol:  []float64{math.MaxFloat64, 0.5},
			want: false,
		},
		{
			name: "difference at combined tolerance",
			a:    math.MaxFloat64,
			b:    -math.MaxFloat64,
			tol:  []float64{math.MaxFloat64, 1},
			want: true,
		},
	}

	for _, c := range cases {
		if got := epsilon.IsCloseF64(c.a, c.b, c.tol...); got != c.want {
			t.Errorf("%s: IsCloseF64(%v, %v, %v)=%v, want=%v", c.name, c.a, c.b, c.tol, got, c.want)
		}
	}
}
