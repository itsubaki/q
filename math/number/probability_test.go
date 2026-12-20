package number_test

import (
	"testing"

	"github.com/itsubaki/q/math/number"
)

func TestSum(t *testing.T) {
	cases := []struct {
		in   []float64
		want float64
	}{
		{
			in:   []float64{1.0, 2.0, 3.0},
			want: 6.0,
		},
		{
			in:   []float64{1.0, 2.0, -3.0},
			want: 0.0,
		},
	}

	for _, c := range cases {
		got := number.Sum(c.in)
		if got != c.want {
			t.Errorf("number.Sum(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
