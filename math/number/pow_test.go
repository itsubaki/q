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
	cases := []struct {
		in   int
		a, b int
		ok   bool
	}{
		{0, 0, 1, true},
		{1, 1, 1, true},
		{9, 3, 2, true},
		{25, 5, 2, true},
		{27, 3, 3, true},
		{49, 7, 2, true},
		{125, 5, 3, true},
		{177147, 3, 11, true},
		{362797056, 6, 11, true},
		{1 << (strconv.IntSize - 2), 2, strconv.IntSize - 2, true},
		{int(^uint(0) >> 1), 0, 0, false},
		{10000, 10, 4, true},
		{10, 0, 0, false},
	}

	for _, c := range cases {
		a, b, ok := number.BaseExp(c.in)
		if a != c.a || b != c.b || ok != c.ok {
			t.Errorf("N=%v, a=%v, b=%v, ok=%v", c.in, a, b, ok)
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
