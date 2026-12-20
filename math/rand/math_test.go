package rand_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/itsubaki/q/math/rand"
)

func ExampleCoprime() {
	p := rand.Coprime(15)

	if slices.Contains([]int{2, 4, 7, 8, 11, 13, 14}, p) {
		fmt.Println("found")
	}

	// Output:
	// found
}

func ExampleConst() {
	c := rand.Const()
	fmt.Printf("%.13f\n", c())
	fmt.Printf("%.13f\n", c())
	fmt.Printf("%.13f\n", c())
	fmt.Printf("%.13f\n", rand.Const(1)())
	fmt.Printf("%.13f\n", rand.Const(1)())
	fmt.Printf("%.13f\n", rand.Const(1)())
	fmt.Printf("%.13f\n", rand.Const(2)())
	fmt.Printf("%.13f\n", rand.Const(3)())
	fmt.Printf("%.13f\n", rand.Const(1, 0)())
	fmt.Printf("%.13f\n", rand.Const(1, 1)())
	fmt.Printf("%.13f\n", rand.Const(1, 2)())

	// Output:
	// 0.9999275824803
	// 0.8856419373529
	// 0.3814775277115
	// 0.2384231908739
	// 0.2384231908739
	// 0.2384231908739
	// 0.8269781200925
	// 0.8353847703964
	// 0.2384231908739
	// 0.3402859786606
	// 0.6764556596678
}

func TestFloat64(t *testing.T) {
	if got := rand.Float64(); !(got >= 0 && got < 1) {
		t.Errorf("Float64() = %v, want a value in [0, 1)", got)
	}
}

func TestConst(t *testing.T) {
	if got := rand.Const()(); !(got >= 0 && got < 1) {
		t.Errorf("Const()() = %v, want a value in [0, 1)", got)
	}
}

func TestCoprime(t *testing.T) {
	cases := []struct {
		N    int
		want int
	}{
		{
			N:    3,
			want: 2,
		},
		{
			N:    4,
			want: 3,
		},
		{
			N:    6,
			want: 5,
		},
	}

	for _, c := range cases {
		if got := rand.Coprime(c.N); got != c.want {
			t.Errorf("rand.Coprime(%v) = %v, want %v", c.N, got, c.want)
		}
	}
}
