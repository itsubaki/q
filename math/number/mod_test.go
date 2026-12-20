package number_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleModExp() {
	// 4^3 mod 21
	v := number.ModExp(4, 3, 21)
	fmt.Println(v)

	// Output:
	// 1
}

func ExampleModExp2() {
	// 7^2^4 mod 15
	v := number.ModExp2(7, 4, 15)
	fmt.Println(v)

	// Output:
	// 1
}

func ExampleModInverse() {
	inv, ok := number.ModInverse(2, 5)
	fmt.Println(inv, ok)

	// Output:
	// 3 true
}

func TestModExp(t *testing.T) {
	cases := []struct {
		name string
		a    int
		r    int
		N    int
		want int
	}{
		{
			name: "zero to zero",
			a:    0,
			r:    0,
			N:    7,
			want: 1,
		},
		{
			name: "zero to zero modulo one",
			a:    0,
			r:    0,
			N:    1,
			want: 0,
		},
		{
			name: "zero base",
			a:    0,
			r:    4,
			N:    7,
			want: 0,
		},
		{
			name: "zero exponent",
			a:    2,
			r:    0,
			N:    7,
			want: 1,
		},
		{
			name: "zero base modulo one",
			a:    0,
			r:    15,
			N:    1,
			want: 0,
		},
		{
			name: "zero exponent modulo one",
			a:    15,
			r:    0,
			N:    1,
			want: 0,
		},
		{
			name: "positive exponent modulo one",
			a:    15,
			r:    3,
			N:    1,
			want: 0,
		},
	}

	for _, c := range cases {
		if got := number.ModExp(c.a, c.r, c.N); got != c.want {
			t.Errorf("%s: got=%d, want=%d", c.name, got, c.want)
		}
	}
}

func TestModExp2(t *testing.T) {
	cases := []struct {
		a, j, N int
		want    int
	}{
		{
			a:    7,
			j:    0,
			N:    15,
			want: 7,
		},
		{
			a:    7,
			j:    1,
			N:    15,
			want: 4,
		},
		{
			a:    7,
			j:    2,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    3,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    4,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    5,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    6,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    7,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    8,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    9,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    10,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    11,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    12,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    13,
			N:    15,
			want: 1,
		},
		{
			a:    7,
			j:    14,
			N:    15,
			want: 1,
		},
		{
			a:    0,
			j:    15,
			N:    15,
			want: 0,
		},
	}

	for _, c := range cases {
		got := number.ModExp2(c.a, c.j, c.N)
		if got != c.want {
			t.Errorf("got=%d, %d^(2^%d) mod %d = %d\n", got, c.a, c.j, c.N, c.want)
		}
	}
}

func TestModInverse(t *testing.T) {
	type want struct {
		Inverse int
		OK      bool
	}

	cases := []struct {
		name string
		a    int
		N    int
		want want
	}{
		{
			name: "identity",
			a:    1,
			N:    5,
			want: want{
				Inverse: 1,
				OK:      true,
			},
		},
		{
			name: "non self inverse",
			a:    2,
			N:    5,
			want: want{
				Inverse: 3,
				OK:      true,
			},
		},
		{
			name: "mod fifteen",
			a:    7,
			N:    15,
			want: want{
				Inverse: 13,
				OK:      true,
			},
		},
		{
			name: "mod twenty one",
			a:    8,
			N:    21,
			want: want{
				Inverse: 8,
				OK:      true,
			},
		},
		{
			name: "mod thirty five",
			a:    6,
			N:    35,
			want: want{
				Inverse: 6,
				OK:      true,
			},
		},
		{
			name: "even modulus",
			a:    3,
			N:    4,
			want: want{
				Inverse: 3,
				OK:      true,
			},
		},
		{
			name: "input exceeds modulus",
			a:    7,
			N:    5,
			want: want{
				Inverse: 3,
				OK:      true,
			},
		},
		{
			name: "negative input",
			a:    -2,
			N:    5,
			want: want{
				Inverse: 2,
				OK:      true,
			},
		},
		{
			name: "largest int modulus",
			a:    2,
			N:    int(^uint(0) >> 1),
			want: want{
				Inverse: int(^uint(0)>>1)/2 + 1,
				OK:      true,
			},
		},
		{
			name: "large coefficient",
			a:    int(^uint(0)>>1) - 1,
			N:    int(^uint(0) >> 1),
			want: want{
				Inverse: int(^uint(0)>>1) - 1,
				OK:      true,
			},
		},
		{
			name: "not coprime",
			a:    6,
			N:    15,
			want: want{
				Inverse: 0,
				OK:      false,
			},
		},
		{
			name: "zero input",
			a:    0,
			N:    5,
			want: want{
				Inverse: 0,
				OK:      false,
			},
		},
		{
			name: "zero modulus",
			a:    2,
			N:    0,
			want: want{
				Inverse: 0,
				OK:      false,
			},
		},
		{
			name: "unit modulus",
			a:    2,
			N:    1,
			want: want{
				Inverse: 0,
				OK:      false,
			},
		},
		{
			name: "negative modulus",
			a:    2,
			N:    -5,
			want: want{
				Inverse: 0,
				OK:      false,
			},
		},
	}

	for _, c := range cases {
		got, ok := number.ModInverse(c.a, c.N)
		if got != c.want.Inverse || ok != c.want.OK {
			t.Errorf("%s: ModInverse(%d, %d) = (%d, %t), want (%d, %t)", c.name, c.a, c.N, got, ok, c.want.Inverse, c.want.OK)
		}
	}
}
