package function_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q"
	F "github.com/itsubaki/q/function"
)

func ExampleMAJ() {
	for i := range 8 {
		qsim := q.New()
		qb := qsim.Zeros(3)

		for j := range qb {
			if i&(1<<(2-j)) != 0 {
				qsim.X(qb[j])
			}
		}

		F.MAJ(qsim, qb[0], qb[1], qb[2])
		for _, s := range qsim.State() {
			fmt.Printf("%03b -> %v\n", i, s)
		}
	}

	// Output:
	// 000 -> [000] ( 1.0000 0.0000i): 1.0000
	// 001 -> [001] ( 1.0000 0.0000i): 1.0000
	// 010 -> [010] ( 1.0000 0.0000i): 1.0000
	// 011 -> [111] ( 1.0000 0.0000i): 1.0000
	// 100 -> [011] ( 1.0000 0.0000i): 1.0000
	// 101 -> [110] ( 1.0000 0.0000i): 1.0000
	// 110 -> [101] ( 1.0000 0.0000i): 1.0000
	// 111 -> [100] ( 1.0000 0.0000i): 1.0000
}

func TestMAJ(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{0b000, 0b000},
		{0b001, 0b001},
		{0b010, 0b010},
		{0b011, 0b111},
		{0b100, 0b011},
		{0b101, 0b110},
		{0b110, 0b101},
		{0b111, 0b100},
	}

	for _, c := range cases {
		qsim := q.New()
		qb := qsim.Zeros(3)

		for i := range qb {
			if c.in&(1<<(2-i)) != 0 {
				qsim.X(qb[i])
			}
		}

		F.MAJ(qsim, qb[0], qb[1], qb[2])
		for i, got := range qsim.Probability() {
			var want float64
			if i == c.want {
				want = 1.0
			}

			if got == want {
				continue
			}

			t.Errorf("probability[%03b]: got=%v, want=%v", i, got, want)
		}
	}
}
