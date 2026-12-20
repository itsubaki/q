package number_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func ExampleIsTrivial() {
	fmt.Println(number.IsTrivial(21, 1, 21))
	fmt.Println(number.IsTrivial(21, 1, 7))

	// Output:
	// true
	// false
}

func TestIsPrime(t *testing.T) {
	cases := []struct {
		in   int
		want bool
	}{
		{
			in:   1,
			want: false,
		},
		{
			in:   2,
			want: true,
		},
		{
			in:   3,
			want: true,
		},
		{
			in:   4,
			want: false,
		},
		{
			in:   5,
			want: true,
		},
		{
			in:   6,
			want: false,
		},
		{
			in:   7,
			want: true,
		},
		{
			in:   8,
			want: false,
		},
		{
			in:   9,
			want: false,
		},
		{
			in:   10,
			want: false,
		},
		{
			in:   11,
			want: true,
		},
		{
			in:   12,
			want: false,
		},
		{
			in:   13,
			want: true,
		},
		{
			in:   14,
			want: false,
		},
		{
			in:   15,
			want: false,
		},
		{
			in:   16,
			want: false,
		},
		{
			in:   17,
			want: true,
		},
		{
			in:   18,
			want: false,
		},
		{
			in:   19,
			want: true,
		},
		{
			in:   20,
			want: false,
		},
		{
			in:   21,
			want: false,
		},
	}

	for _, c := range cases {
		got := number.IsPrime(c.in)
		if got != c.want {
			t.Errorf("number.IsPrime(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestIsOdd(t *testing.T) {
	cases := []struct {
		in   int
		want bool
	}{
		{
			in:   1,
			want: true,
		},
		{
			in:   2,
			want: false,
		},
		{
			in:   3,
			want: true,
		},
		{
			in:   4,
			want: false,
		},
	}

	for _, c := range cases {
		if got := number.IsOdd(c.in); got != c.want {
			t.Errorf("number.IsOdd(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
