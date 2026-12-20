package number_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/number"
)

func ExampleContinuedFraction_tol() {
	m := 0.39031982421875
	cf := number.ContinuedFraction(m, 1e-5)
	fmt.Println(cf)

	s, r, d := number.Convergent(cf)
	fmt.Printf("%v/%v=%v\n", s, r, d)

	// Output:
	// [0 2 1 1 3 1 1 7 3 1 1 1 4]
	// 6395/16384=0.39031982421875
}

func ExampleContinuedFraction() {
	cf := number.ContinuedFraction(0.8125)
	s, r, d := number.Convergent(cf)
	fmt.Printf("%v %v/%v=%v\n", cf, s, r, d)

	// Output:
	// [0 1 4 3] 13/16=0.8125
}

func ExampleConvergent() {
	cf := number.ContinuedFraction(number.Ldexp(341, -11))
	for i := range cf {
		s, r, d := number.Convergent(cf[:i+1])
		fmt.Printf("%v: %v/%v=%v\n", cf[:i+1], s, r, d)
	}

	// Output:
	// [0]: 0/1=0
	// [0 6]: 1/6=0.16666666666666666
	// [0 6 170]: 170/1021=0.1665034280117532
	// [0 6 170 2]: 341/2048=0.16650390625
}

func ExampleConvergent_n0() {
	var cf []int
	s, r, d := number.Convergent(cf)
	fmt.Println(s, r, d)

	// Output:
	// 0 1 0
}

func TestConvergent(t *testing.T) {
	cases := []struct {
		name  string
		cf    []int
		wantP int
		wantQ int
	}{
		{
			name:  "finite continued fraction",
			cf:    []int{3, 7, 16},
			wantP: 355,
			wantQ: 113,
		},
		{
			name:  "largest representable numerator",
			cf:    []int{math.MaxInt - 1, 1},
			wantP: math.MaxInt,
			wantQ: 1,
		},
		{
			name:  "numerator addition overflows",
			cf:    []int{math.MaxInt, 1},
			wantP: math.MaxInt,
			wantQ: 1,
		},
		{
			name:  "negative numerator overflows",
			cf:    []int{math.MinInt, 2},
			wantP: math.MinInt,
			wantQ: 1,
		},
		{
			name:  "denominator addition overflows",
			cf:    []int{0, math.MaxInt, 1},
			wantP: 1,
			wantQ: math.MaxInt,
		},
		{
			name:  "denominator multiplication overflows",
			cf:    []int{0, math.MaxInt, 3, 2},
			wantP: 1,
			wantQ: math.MaxInt,
		},
	}

	for _, c := range cases {
		if p, q, _ := number.Convergent(c.cf); p != c.wantP || q != c.wantQ {
			t.Errorf("%s: got=%d/%d, want=%d/%d", c.name, p, q, c.wantP, c.wantQ)
		}
	}
}

func TestConvergent_roundTrip(t *testing.T) {
	cases := []struct {
		name string
		cf   []int
		want float64
	}{
		{
			name: "denominator previously became negative",
			cf:   number.ContinuedFraction(0.0002345),
			want: 0.0002345,
		},
		{
			name: "large power of two denominator",
			cf:   number.ContinuedFraction(0.0001234567),
			want: 0.0001234567,
		},
		{
			name: "denominator previously became zero",
			cf:   number.ContinuedFraction(1.23456789e-6),
			want: 1.23456789e-6,
		},
	}

	for _, c := range cases {
		p, q, got := number.Convergent(c.cf)
		if p <= 0 || q <= 0 {
			t.Errorf("%s: expected a positive fraction, got=%d/%d", c.name, p, q)
		}

		if !epsilon.IsCloseF64(got, c.want, 0, 1e-13) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestContinuedFraction(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		cf   []int
		s    int
		r    int
		d    float64
		tol  []float64
	}{
		{
			name: "1.0 / 16.0",
			in:   1.0 / 16.0,
			cf:   []int{0, 16},
			s:    1,
			r:    16,
			d:    0.0625,
		},
		{
			name: "4.0 / 16.0",
			in:   4.0 / 16.0,
			cf:   []int{0, 4},
			s:    1,
			r:    4,
			d:    0.25,
		},
		{
			name: "7.0 / 16.0",
			in:   7.0 / 16.0,
			cf:   []int{0, 2, 3, 2},
			s:    7,
			r:    16,
			d:    0.4375,
		},
		{
			name: "13.0 / 16.0",
			in:   13.0 / 16.0,
			cf:   []int{0, 1, 4, 3},
			s:    13,
			r:    16,
			d:    0.8125,
		},
		{
			name: "0.42857",
			in:   0.42857,
			cf:   []int{0, 2, 2, 1},
			s:    3,
			r:    7,
			d:    0.42857142857142855,
			tol:  []float64{1e-3, 1e-3},
		},
		{
			name: "0.166656494140625",
			in:   0.166656494140625,
			cf:   []int{0, 6},
			s:    1,
			r:    6,
			d:    0.16666666666666666,
			tol:  []float64{1e-3, 1e-3},
		},
		{
			name: "2.38461538462",
			in:   2.38461538462,
			cf:   []int{2, 2, 1, 1, 2},
			s:    31,
			r:    13,
			d:    2.3846153846153846,
		},
		{
			name: "0.0",
			in:   0.0,
			cf:   []int{0},
			s:    0,
			r:    1,
			d:    0,
		},
		{
			name: "1.0",
			in:   1.0,
			cf:   []int{1},
			s:    1,
			r:    1,
			d:    1,
		},
		{
			name: "1.5",
			in:   1.5,
			cf:   []int{1, 2},
			s:    3,
			r:    2,
			d:    1.5,
		},
		{
			name: "2.0",
			in:   2.0,
			cf:   []int{2},
			s:    2,
			r:    1,
			d:    2.0,
		},
		{
			name: "roundoff in repeated reciprocals",
			in:   6395.0 / 16384,
			cf:   []int{0, 2, 1, 1, 3, 1, 1, 7, 3, 1, 1, 1, 4},
			s:    6395,
			r:    16384,
			d:    0.39031982421875,
		},
		{
			name: "zero tolerance",
			in:   341.0 / 2048,
			cf:   []int{0, 6, 170, 2},
			s:    341,
			r:    2048,
			d:    0.16650390625,
			tol:  []float64{0},
		},
		{
			name: "negative fraction",
			in:   -7.0 / 16,
			cf:   []int{0, -2, -3, -2},
			s:    7,
			r:    -16,
			d:    -0.4375,
		},
	}

	for _, c := range cases {
		f := number.ContinuedFraction(c.in, c.tol...)
		if !slices.Equal(f, c.cf) {
			t.Errorf("%s: got=%v, want=%v", c.name, f, c.cf)
		}

		if s, r, d := number.Convergent(f); s != c.s || r != c.r || d != c.d {
			t.Errorf("%s: got=%v/%v=%v, want=%v/%v=%v", c.name, s, r, d, c.s, c.r, c.d)
		}
	}
}
