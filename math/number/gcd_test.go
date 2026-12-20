package number_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleGCD() {
	gcd := number.GCD(15, 7)
	fmt.Println(gcd)

	// Output:
	// 1
}

func TestGCD(t *testing.T) {
	cases := []struct {
		a, b int
		want int
	}{
		{
			a:    15,
			b:    2,
			want: 1,
		},
		{
			a:    15,
			b:    4,
			want: 1,
		},
		{
			a:    15,
			b:    7,
			want: 1,
		},
		{
			a:    15,
			b:    11,
			want: 1,
		},
		{
			a:    15,
			b:    13,
			want: 1,
		},
		{
			a:    15,
			b:    14,
			want: 1,
		},
	}

	for _, c := range cases {
		got := number.GCD(c.a, c.b)
		if got != c.want {
			t.Errorf("number.GCD(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
