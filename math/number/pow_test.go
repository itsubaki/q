package number_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleLdexp() {
	fmt.Println(number.Ldexp(1, -2))
	fmt.Println(number.Ldexp(3, -2))
	fmt.Println(number.Ldexp(3, 4))

	// Output:
	// 0.25
	// 0.75
	// 48
}

func ExampleBaseExp() {
	a, b, ok := number.BaseExp(125)
	fmt.Printf("%v^%v %v", a, b, ok)

	// Output:
	// 5^3 true
}

func TestBaseExp(t *testing.T) {
	type want struct {
		Base     int
		Exponent int
		OK       bool
	}

	cases := []struct {
		in   int
		want want
	}{
		{
			in: 0,
			want: want{
				Base:     0,
				Exponent: 1,
				OK:       true,
			},
		},
		{
			in: 1,
			want: want{
				Base:     1,
				Exponent: 1,
				OK:       true,
			},
		},
		{
			in: 9,
			want: want{
				Base:     3,
				Exponent: 2,
				OK:       true,
			},
		},
		{
			in: 25,
			want: want{
				Base:     5,
				Exponent: 2,
				OK:       true,
			},
		},
		{
			in: 27,
			want: want{
				Base:     3,
				Exponent: 3,
				OK:       true,
			},
		},
		{
			in: 49,
			want: want{
				Base:     7,
				Exponent: 2,
				OK:       true,
			},
		},
		{
			in: 125,
			want: want{
				Base:     5,
				Exponent: 3,
				OK:       true,
			},
		},
		{
			in: 177147,
			want: want{
				Base:     3,
				Exponent: 11,
				OK:       true,
			},
		},
		{
			in: 362797056,
			want: want{
				Base:     6,
				Exponent: 11,
				OK:       true,
			},
		},
		{
			in: 1 << (strconv.IntSize - 2),
			want: want{
				Base:     2,
				Exponent: strconv.IntSize - 2,
				OK:       true,
			},
		},
		{
			in: int(^uint(0) >> 1),
			want: want{
				Base:     0,
				Exponent: 0,
				OK:       false,
			},
		},
		{
			in: 10000,
			want: want{
				Base:     10,
				Exponent: 4,
				OK:       true,
			},
		},
		{
			in: 10,
			want: want{
				Base:     0,
				Exponent: 0,
				OK:       false,
			},
		},
	}

	for _, c := range cases {
		base, exponent, ok := number.BaseExp(c.in)
		if base != c.want.Base || exponent != c.want.Exponent || ok != c.want.OK {
			t.Errorf("BaseExp(%d) = (%d, %d, %t), want (%d, %d, %t)",
				c.in, base, exponent, ok, c.want.Base, c.want.Exponent, c.want.OK)
		}
	}
}

func TestPow(t *testing.T) {
	cases := []struct {
		name string
		a    int
		r    int
		want int
	}{
		{
			name: "zero to zero",
			a:    0,
			r:    0,
			want: 1,
		},
		{
			name: "zero base",
			a:    0,
			r:    4,
			want: 0,
		},
		{
			name: "zero exponent",
			a:    2,
			r:    0,
			want: 1,
		},
		{
			name: "positive exponent",
			a:    2,
			r:    3,
			want: 8,
		},
	}

	for _, c := range cases {
		if got := number.Pow(c.a, c.r); got != c.want {
			t.Errorf("%s: got=%d, want=%d", c.name, got, c.want)
		}
	}
}
