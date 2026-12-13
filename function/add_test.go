package function_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/itsubaki/q"
	F "github.com/itsubaki/q/function"
	"github.com/itsubaki/q/quantum/qubit"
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

func ExampleAdd() {
	qsim := q.New()
	a := qsim.Zeros(3)
	b := qsim.Zeros(3)
	carry := qsim.Zero()

	qsim.X(a[2])       // a = 1
	qsim.X(b[1], b[2]) // b = 3

	F.Add(qsim, a, b, carry)
	for _, s := range qsim.State(a, b, carry) {
		fmt.Println(s)
	}

	// Output:
	// [001 100 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleInvAdd() {
	qsim := q.New()
	a := qsim.From("001") // a = 1
	b := qsim.From("100") // b = 4
	carry := qsim.Zero()

	F.InvAdd(qsim, a, b, carry)
	for _, s := range qsim.State(a, b, carry) {
		fmt.Println(s)
	}

	// Output:
	// [001 011 0] ( 1.0000 0.0000i): 1.0000
}

func TestMAJ(t *testing.T) {
	cases := []struct {
		in   int
		want []float64
	}{
		{0b000, []float64{1, 0, 0, 0, 0, 0, 0, 0}},
		{0b001, []float64{0, 1, 0, 0, 0, 0, 0, 0}},
		{0b010, []float64{0, 0, 1, 0, 0, 0, 0, 0}},
		{0b011, []float64{0, 0, 0, 0, 0, 0, 0, 1}},
		{0b100, []float64{0, 0, 0, 1, 0, 0, 0, 0}},
		{0b101, []float64{0, 0, 0, 0, 0, 0, 1, 0}},
		{0b110, []float64{0, 0, 0, 0, 0, 1, 0, 0}},
		{0b111, []float64{0, 0, 0, 0, 1, 0, 0, 0}},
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
			if got == c.want[i] {
				continue
			}

			t.Errorf("probability[%03b]: got=%v, want=%v", i, got, c.want[i])
		}
	}
}

func TestAdd(t *testing.T) {
	cases := []struct {
		name  string
		a     string
		b     string
		carry string
		want  []qubit.State // a, b, carry after addition
	}{
		{
			name:  "zero plus zero",
			a:     "0",
			b:     "0",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "000")},
		},
		{
			name:  "zero plus one",
			a:     "0",
			b:     "1",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "010")},
		},
		{
			name:  "one plus zero",
			a:     "1",
			b:     "0",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "110")},
		},
		{
			name:  "one bit overflow",
			a:     "1",
			b:     "1",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "100")},
		},
		{
			name:  "one plus three",
			a:     "001",
			b:     "011",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "0011000")},
		},
		{
			name:  "three plus one",
			a:     "011",
			b:     "001",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "0111000")},
		},
		{
			name:  "three bit overflow",
			a:     "001",
			b:     "111",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "0010000")},
		},
		{
			name:  "carry in",
			a:     "01",
			b:     "01",
			carry: "1",
			want:  []qubit.State{qubit.NewState(1, "01111")},
		},
		{
			name:  "carry in with overflow",
			a:     "01",
			b:     "10",
			carry: "1",
			want:  []qubit.State{qubit.NewState(1, "01001")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.Add(qsim, a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestAdd_superposition(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want []qubit.State
	}{
		{
			name: "zero and one plus one",
			a:    "+",
			b:    "1",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "010"), // 0 + 1 = 1
				qubit.NewState(1/math.Sqrt2, "100"), // 1 + 1 = 0 (overflow)
			},
		},
		{
			name: "relative phase is preserved",
			a:    "-",
			b:    "1",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "010"),
				qubit.NewState(-1/math.Sqrt2, "100"),
			},
		},
		{
			name: "one plus zero and one",
			a:    "01",
			b:    "0+",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "01010"), // 1 + 0 = 1
				qubit.NewState(1/math.Sqrt2, "01100"), // 1 + 1 = 2
			},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.Zero()

		F.Add(qsim, a, b, carry)
		if got := qsim.State(); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvAdd(t *testing.T) {
	cases := []struct {
		name  string
		a     string
		b     string
		carry string
		want  []qubit.State // a, b, carry after subtraction
	}{
		{
			name:  "zero minus zero",
			a:     "0",
			b:     "0",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "000")},
		},
		{
			name:  "one minus zero",
			a:     "0",
			b:     "1",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "010")},
		},
		{
			name:  "one minus one",
			a:     "1",
			b:     "1",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "100")},
		},
		{
			name:  "one bit underflow",
			a:     "1",
			b:     "0",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "110")},
		},
		{
			name:  "four minus one",
			a:     "001",
			b:     "100",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "0010110")},
		},
		{
			name:  "three bit underflow",
			a:     "001",
			b:     "000",
			carry: "0",
			want:  []qubit.State{qubit.NewState(1, "0011110")},
		},
		{
			name:  "carry in",
			a:     "01",
			b:     "11",
			carry: "1",
			want:  []qubit.State{qubit.NewState(1, "01011")},
		},
		{
			name:  "carry in with underflow",
			a:     "01",
			b:     "01",
			carry: "1",
			want:  []qubit.State{qubit.NewState(1, "01111")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.InvAdd(qsim, a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvAdd_roundTrip(t *testing.T) {
	cases := []struct {
		name  string
		a     string
		b     string
		carry string
		want  []qubit.State
	}{
		{
			name:  "addition with overflow",
			a:     "001",
			b:     "111",
			carry: "0",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("0011110")
				return qsim.State()
			}(),
		},
		{
			name:  "superposition with relative phase",
			a:     "0-",
			b:     "+1",
			carry: "0",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("0-+10")
				return qsim.State()
			}(),
		},
		{
			name:  "carry in superposition",
			a:     "01",
			b:     "10",
			carry: "+",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("0110+")
				return qsim.State()
			}(),
		},
		{
			name:  "empty registers",
			a:     "",
			b:     "",
			carry: "0",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("0")
				return qsim.State()
			}(),
		},
	}

	for _, c := range cases {
		qsim := q.New()
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.Add(qsim, a, b, carry[0])
		F.InvAdd(qsim, a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}
