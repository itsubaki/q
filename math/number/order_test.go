package number_test

import (
	"fmt"
	"math"
	"math/bits"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleFindOrder_mod15() {
	s, r, d, ok := number.FindOrder(7, 15, number.Ldexp(6, -3))
	fmt.Printf("%v/%v=%v %v\n", s, r, d, ok)
	fmt.Printf("%d^%d mod %d = %v\n", 7, r, 15, number.ModExp(7, r, 15))

	// Output:
	// 3/4=0.75 true
	// 7^4 mod 15 = 1
}

func ExampleFindOrder_mod21a2() {
	s, r, d, ok := number.FindOrder(2, 21, number.Ldexp(85, -9))
	fmt.Printf("%v/%v=%v %v\n", s, r, d, ok)
	fmt.Printf("%d^%d mod %d = %v\n", 2, r, 21, number.ModExp(2, r, 21))

	// Output:
	// 1/6=0.16666666666666666 true
	// 2^6 mod 21 = 1
}

func ExampleFindOrder_mod21a4() {
	s, r, d, ok := number.FindOrder(4, 21, number.Ldexp(85, -8))
	fmt.Printf("%v/%v=%v %v\n", s, r, d, ok)
	fmt.Printf("%d^%d mod %d = %v\n", 4, r, 21, number.ModExp(4, r, 21))

	// Output:
	// 1/3=0.3333333333333333 true
	// 4^3 mod 21 = 1
}

func TestFindOrder(t *testing.T) {
	type want struct {
		S     int
		R     int
		Value float64
		OK    bool
	}

	cases := []struct {
		a, N int
		m    float64
		tol  []float64
		want want
	}{
		{
			a: 1,
			N: 15,
			m: 0,
			want: want{
				S:     0,
				R:     1,
				Value: 0,
				OK:    true,
			},
		},
		{
			a: 1,
			N: 15,
			m: 0.25,
			want: want{
				S:     0,
				R:     1,
				Value: 0,
				OK:    true,
			},
		},
		{
			a: 2,
			N: 15,
			m: -0.5,
			want: want{
				S:     -1,
				R:     2,
				Value: -0.5,
				OK:    false,
			},
		},
		{
			a: 7,
			N: 15,
			m: -0.25,
			want: want{
				S:     -1,
				R:     4,
				Value: -0.25,
				OK:    true,
			},
		},
		{
			a:   2,
			N:   15,
			m:   math.Ldexp(-1, -(bits.UintSize - 1)),
			tol: []float64{0},
			want: want{
				S:     0,
				R:     1,
				Value: 0,
				OK:    false,
			},
		},
		{
			a: 7,
			N: 15,
			m: number.Ldexp(2, -3),
			want: want{
				S:     1,
				R:     4,
				Value: 0.25,
				OK:    true,
			},
		},
		{
			a: 7,
			N: 15,
			m: number.Ldexp(4, -3),
			want: want{
				S:     1,
				R:     2,
				Value: 0.50,
				OK:    false,
			},
		},
		{
			a: 7,
			N: 15,
			m: number.Ldexp(6, -3),
			want: want{
				S:     3,
				R:     4,
				Value: 0.75,
				OK:    true,
			},
		},
		{
			a: 7,
			N: 15,
			m: number.Ldexp(1, -1),
			want: want{
				S:     1,
				R:     2,
				Value: 0.5,
				OK:    false,
			},
		},
	}

	for _, c := range cases {
		s, r, d, ok := number.FindOrder(c.a, c.N, c.m, c.tol...)
		if s != c.want.S || r != c.want.R || d != c.want.Value || ok != c.want.OK {
			t.Errorf("FindOrder(%d, %d, %v) = (%d, %d, %v, %t), want (%d, %d, %v, %t)", c.a, c.N, c.m, s, r, d, ok, c.want.S, c.want.R, c.want.Value, c.want.OK)
		}
	}
}
