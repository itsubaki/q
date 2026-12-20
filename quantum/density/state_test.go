package density_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/quantum/density"
	"github.com/itsubaki/q/quantum/qubit"
)

func ExampleNormalize() {
	normalized := density.Normalize([]density.WeightedState{
		{Probability: 1, Qubit: qubit.Zero()},
		{Probability: 2, Qubit: qubit.One()},
		{Probability: 3, Qubit: qubit.Plus()},
	})

	for _, s := range normalized {
		fmt.Printf("%.4f\n", s.Probability)
	}

	// Output:
	// 0.1667
	// 0.3333
	// 0.5000
}

func TestNormalize(t *testing.T) {
	cases := []struct {
		name string
		in   []density.WeightedState
		want []float64
	}{
		{
			name: "weights one to three",
			in: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 3,
					Qubit:       qubit.One(),
				},
			},
			want: []float64{0.25, 0.75},
		},
		{
			name: "equal weights",
			in: []density.WeightedState{
				{
					Probability: 1e308,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 1e308,
					Qubit:       qubit.One(),
				},
			},
			want: []float64{0.5, 0.5},
		},
		{
			name: "unequal weights",
			in: []density.WeightedState{
				{
					Probability: 5e307,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 1.5e308,
					Qubit:       qubit.One(),
				},
			},
			want: []float64{0.25, 0.75},
		},
	}

	for _, c := range cases {
		got := density.Normalize(c.in)
		if len(got) != len(c.want) {
			t.Errorf("%s: len(got)=%d, want=%d", c.name, len(got), len(c.want))
			continue
		}

		for i, want := range c.want {
			if p := got[i].Probability; p != want {
				t.Errorf("%s: probability[%d]=%v, want=%v", c.name, i, p, want)
			}
		}
	}
}
