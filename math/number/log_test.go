package number_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleLog2() {
	fmt.Println(number.Log2(8))
	fmt.Println(number.Log2(32))
	fmt.Println(number.Log2(15))
	fmt.Println(number.Log2(20))

	// Output:
	// 3
	// 5
	// 3
	// 4
}

func ExampleIsPowOf2() {
	fmt.Println(number.IsPowOf2(8))
	fmt.Println(number.IsPowOf2(32))
	fmt.Println(number.IsPowOf2(15))
	fmt.Println(number.IsPowOf2(20))

	// Output:
	// true
	// true
	// false
	// false
}

func TestLog2(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{
			n:    1,
			want: 0,
		},
		{
			n:    2,
			want: 1,
		},
		{
			n:    4,
			want: 2,
		},
		{
			n:    8,
			want: 3,
		},
		{
			n:    16,
			want: 4,
		},
		{
			n:    32,
			want: 5,
		},
		{
			n:    64,
			want: 6,
		},
		{
			n:    128,
			want: 7,
		},
		{
			n:    256,
			want: 8,
		},
		{
			n:    512,
			want: 9,
		},
		{
			n:    1024,
			want: 10,
		},
		{
			n:    2048,
			want: 11,
		},
		{
			n:    4096,
			want: 12,
		},
		{
			n:    8192,
			want: 13,
		},
	}

	for _, c := range cases {
		got := number.Log2(c.n)
		if got != c.want {
			t.Errorf("number.Log2(%v) = %v, want %v", c.n, got, c.want)
		}
	}
}
