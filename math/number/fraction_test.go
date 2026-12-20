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
	type want struct {
		P int
		Q int
	}

	cases := []struct {
		name string
		cf   []int
		want want
	}{
		{
			name: "finite continued fraction",
			cf:   []int{3, 7, 16},
			want: want{
				P: 355,
				Q: 113,
			},
		},
		{
			name: "largest representable numerator",
			cf:   []int{math.MaxInt - 1, 1},
			want: want{
				P: math.MaxInt,
				Q: 1,
			},
		},
		{
			name: "numerator addition overflows",
			cf:   []int{math.MaxInt, 1},
			want: want{
				P: math.MaxInt,
				Q: 1,
			},
		},
		{
			name: "negative numerator overflows",
			cf:   []int{math.MinInt, 2},
			want: want{
				P: math.MinInt,
				Q: 1,
			},
		},
		{
			name: "denominator addition overflows",
			cf:   []int{0, math.MaxInt, 1},
			want: want{
				P: 1,
				Q: math.MaxInt,
			},
		},
		{
			name: "denominator multiplication overflows",
			cf:   []int{0, math.MaxInt, 3, 2},
			want: want{
				P: 1,
				Q: math.MaxInt,
			},
		},
	}

	for _, c := range cases {
		if p, q, _ := number.Convergent(c.cf); p != c.want.P || q != c.want.Q {
			t.Errorf("%s: got=%d/%d, want=%d/%d", c.name, p, q, c.want.P, c.want.Q)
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
	type want struct {
		Terms []int
		S     int
		R     int
		Value float64
	}

	cases := []struct {
		name string
		in   float64
		tol  []float64
		want want
	}{
		{
			name: "1.0 / 16.0",
			in:   1.0 / 16.0,
			want: want{
				Terms: []int{0, 16},
				S:     1,
				R:     16,
				Value: 0.0625,
			},
		},
		{
			name: "4.0 / 16.0",
			in:   4.0 / 16.0,
			want: want{
				Terms: []int{0, 4},
				S:     1,
				R:     4,
				Value: 0.25,
			},
		},
		{
			name: "7.0 / 16.0",
			in:   7.0 / 16.0,
			want: want{
				Terms: []int{0, 2, 3, 2},
				S:     7,
				R:     16,
				Value: 0.4375,
			},
		},
		{
			name: "13.0 / 16.0",
			in:   13.0 / 16.0,
			want: want{
				Terms: []int{0, 1, 4, 3},
				S:     13,
				R:     16,
				Value: 0.8125,
			},
		},
		{
			name: "0.42857",
			in:   0.42857,
			tol:  []float64{1e-3, 1e-3},
			want: want{
				Terms: []int{0, 2, 2, 1},
				S:     3,
				R:     7,
				Value: 0.42857142857142855,
			},
		},
		{
			name: "0.166656494140625",
			in:   0.166656494140625,
			tol:  []float64{1e-3, 1e-3},
			want: want{
				Terms: []int{0, 6},
				S:     1,
				R:     6,
				Value: 0.16666666666666666,
			},
		},
		{
			name: "2.38461538462",
			in:   2.38461538462,
			want: want{
				Terms: []int{2, 2, 1, 1, 2},
				S:     31,
				R:     13,
				Value: 2.3846153846153846,
			},
		},
		{
			name: "0.0",
			in:   0.0,
			want: want{
				Terms: []int{0},
				S:     0,
				R:     1,
				Value: 0,
			},
		},
		{
			name: "1.0",
			in:   1.0,
			want: want{
				Terms: []int{1},
				S:     1,
				R:     1,
				Value: 1,
			},
		},
		{
			name: "1.5",
			in:   1.5,
			want: want{
				Terms: []int{1, 2},
				S:     3,
				R:     2,
				Value: 1.5,
			},
		},
		{
			name: "2.0",
			in:   2.0,
			want: want{
				Terms: []int{2},
				S:     2,
				R:     1,
				Value: 2.0,
			},
		},
		{
			name: "roundoff in repeated reciprocals",
			in:   6395.0 / 16384,
			want: want{
				Terms: []int{0, 2, 1, 1, 3, 1, 1, 7, 3, 1, 1, 1, 4},
				S:     6395,
				R:     16384,
				Value: 0.39031982421875,
			},
		},
		{
			name: "zero tolerance",
			in:   341.0 / 2048,
			tol:  []float64{0},
			want: want{
				Terms: []int{0, 6, 170, 2},
				S:     341,
				R:     2048,
				Value: 0.16650390625,
			},
		},
		{
			name: "negative fraction",
			in:   -7.0 / 16,
			want: want{
				Terms: []int{0, -2, -3, -2},
				S:     7,
				R:     -16,
				Value: -0.4375,
			},
		},
	}

	for _, c := range cases {
		f := number.ContinuedFraction(c.in, c.tol...)
		if !slices.Equal(f, c.want.Terms) {
			t.Errorf("%s: got=%v, want=%v", c.name, f, c.want.Terms)
		}

		if s, r, d := number.Convergent(f); s != c.want.S || r != c.want.R || d != c.want.Value {
			t.Errorf("%s: got=%v/%v=%v, want=%v/%v=%v", c.name, s, r, d, c.want.S, c.want.R, c.want.Value)
		}
	}
}
