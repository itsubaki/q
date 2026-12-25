package function_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/itsubaki/q"
	F "github.com/itsubaki/q/function"
	"github.com/itsubaki/q/quantum/qubit"
)

func ExampleCAdd() {
	qsim := q.New()
	control := qsim.One()
	a := qsim.From("001") // a = 1
	b := qsim.From("011") // b = 3
	carry := qsim.Zero()

	F.CAdd(qsim, control, a, b, carry)
	for _, s := range q.Trunc(qsim.State(control, a, b, carry)) {
		fmt.Println(s)
	}

	// Output:
	// [1 001 100 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleInvCAdd() {
	qsim := q.New()
	control := qsim.One()
	a := qsim.From("001") // a = 1
	b := qsim.From("100") // b = 4
	carry := qsim.Zero()

	F.InvCAdd(qsim, control, a, b, carry)
	for _, s := range q.Trunc(qsim.State(control, a, b, carry)) {
		fmt.Println(s)
	}

	// Output:
	// [1 001 011 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleCModAdd() {
	qsim := q.New()
	control := qsim.One()
	target := qsim.From("0100") // 4, including a leading scratch bit

	// workspace
	work := qsim.Zeros(4)
	carry := qsim.Zero()
	underflow := qsim.Zero()

	F.CModAdd(qsim, 3, 5, control, target, work, carry, underflow)
	for _, s := range q.Trunc(qsim.State(control, target, work, carry, underflow)) {
		fmt.Println(s)
	}

	// Output:
	// [1 0010 0000 0 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleCModMulAdd() {
	qsim := q.New()
	control := qsim.One()
	source := qsim.From("010")  // 2
	target := qsim.From("0001") // 1

	// workspace
	work := qsim.Zeros(4)
	carry := qsim.Zero()
	underflow := qsim.Zero()
	mulControl := qsim.Zero()

	F.CModMulAdd(qsim, 2, 5, control, source, target, work, carry, underflow, mulControl)
	for _, s := range q.Trunc(qsim.State(control, source, target, work, carry, underflow, mulControl)) {
		fmt.Println(s)
	}

	// Output:
	// [1 010 0000 0000 0 0 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleInvCModMulAdd() {
	qsim := q.New()
	control := qsim.One()
	source := qsim.From("010")  // 2
	target := qsim.From("0000") // 0

	// workspace
	work := qsim.Zeros(4)
	carry := qsim.Zero()
	underflow := qsim.Zero()
	mulControl := qsim.Zero()

	F.InvCModMulAdd(qsim, 2, 5, control, source, target, work, carry, underflow, mulControl)
	for _, s := range q.Trunc(qsim.State(control, source, target, work, carry, underflow, mulControl)) {
		fmt.Println(s)
	}

	// Output:
	// [1 010 0001 0000 0 0 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleCModMul() {
	qsim := q.New()
	control := qsim.One()
	target := qsim.From("100") // 4
	product := qsim.Zeros(4)

	// workspace
	work := qsim.Zeros(4)
	carry := qsim.Zero()
	underflow := qsim.Zero()
	mulControl := qsim.Zero()

	if err := F.CModMul(qsim, 2, 5, control, target, product, work, carry, underflow, mulControl); err != nil {
		fmt.Println(err)
		return
	}

	for _, s := range q.Trunc(qsim.State(control, target, product, work, carry, underflow, mulControl)) {
		fmt.Println(s)
	}

	// Output:
	// [1 011 0000 0000 0 0 0] ( 1.0000 0.0000i): 1.0000
}

func ExampleCModExp2() {
	qsim := q.New()
	control := qsim.One()
	target := qsim.From("010") // 2

	// workspace
	product := qsim.Zeros(4)
	work := qsim.Zeros(4)
	carry := qsim.Zero()
	underflow := qsim.Zero()
	mulControl := qsim.Zero()

	if err := F.CModExp2(qsim, 2, 1, 5, control, target, product, work, carry, underflow, mulControl); err != nil {
		fmt.Println(err)
		return
	}

	for _, s := range q.Trunc(qsim.State(control, target, product, work, carry, underflow, mulControl)) {
		fmt.Println(s)
	}

	// Output:
	// [1 011 0000 0000 0 0 0] ( 1.0000 0.0000i): 1.0000
}

func TestCAdd(t *testing.T) {
	cases := []struct {
		name    string
		control string
		a       string
		b       string
		carry   string
		want    []qubit.State // control, a, b, carry after controlled addition
	}{
		{
			name:    "control zero",
			control: "0",
			a:       "001",
			b:       "011",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "00010110")},
		},
		{
			name:    "control zero with carry in",
			control: "0",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    []qubit.State{qubit.NewState(1, "001011")},
		},
		{
			name:    "zero plus zero",
			control: "1",
			a:       "0",
			b:       "0",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "1000")},
		},
		{
			name:    "one plus zero",
			control: "1",
			a:       "1",
			b:       "0",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "1110")},
		},
		{
			name:    "one bit overflow",
			control: "1",
			a:       "1",
			b:       "1",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "1100")},
		},
		{
			name:    "one plus three",
			control: "1",
			a:       "001",
			b:       "011",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10011000")},
		},
		{
			name:    "three bit overflow",
			control: "1",
			a:       "001",
			b:       "111",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10010000")},
		},
		{
			name:    "carry in",
			control: "1",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    []qubit.State{qubit.NewState(1, "101111")},
		},
		{
			name:    "empty registers",
			control: "1",
			a:       "",
			b:       "",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.CAdd(qsim, control[0], a, b, carry[0])
		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCAdd_superposition(t *testing.T) {
	cases := []struct {
		name    string
		control string
		a       string
		b       string
		want    []qubit.State
	}{
		{
			name:    "control in superposition",
			control: "+",
			a:       "001",
			b:       "011",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "001", "011", "0"), // unchanged
				qubit.NewState(1/math.Sqrt2, "1", "001", "100", "0"), // 1 + 3 = 4
			},
		},
		{
			name:    "control relative phase is preserved",
			control: "-",
			a:       "001",
			b:       "011",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "001", "011", "0"),
				qubit.NewState(-1/math.Sqrt2, "1", "001", "100", "0"),
			},
		},
		{
			name:    "control zero preserves input superposition",
			control: "0",
			a:       "-",
			b:       "1",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "0", "1", "0"),
				qubit.NewState(-1/math.Sqrt2, "0", "1", "1", "0"),
			},
		},
		{
			name:    "control one adds input superposition",
			control: "1",
			a:       "-",
			b:       "1",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "1", "0", "1", "0"),  // 0 + 1 = 1
				qubit.NewState(-1/math.Sqrt2, "1", "1", "0", "0"), // 1 + 1 = 0 (overflow)
			},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.Zero()

		F.CAdd(qsim, control[0], a, b, carry)
		if got := q.Trunc(qsim.State(control[0], a, b, carry)); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvCAdd(t *testing.T) {
	cases := []struct {
		name    string
		control string
		a       string
		b       string
		carry   string
		want    []qubit.State // control, a, b, carry after controlled subtraction
	}{
		{
			name:    "control zero",
			control: "0",
			a:       "001",
			b:       "100",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "00011000")},
		},
		{
			name:    "control zero with carry in",
			control: "0",
			a:       "01",
			b:       "11",
			carry:   "1",
			want:    []qubit.State{qubit.NewState(1, "001111")},
		},
		{
			name:    "one minus one",
			control: "1",
			a:       "1",
			b:       "1",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "1100")},
		},
		{
			name:    "one bit underflow",
			control: "1",
			a:       "1",
			b:       "0",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "1110")},
		},
		{
			name:    "four minus one",
			control: "1",
			a:       "001",
			b:       "100",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10010110")},
		},
		{
			name:    "three bit underflow",
			control: "1",
			a:       "001",
			b:       "000",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10011110")},
		},
		{
			name:    "carry in",
			control: "1",
			a:       "01",
			b:       "11",
			carry:   "1",
			want:    []qubit.State{qubit.NewState(1, "101011")},
		},
		{
			name:    "carry in with underflow",
			control: "1",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    []qubit.State{qubit.NewState(1, "101111")},
		},
		{
			name:    "empty registers",
			control: "1",
			a:       "",
			b:       "",
			carry:   "0",
			want:    []qubit.State{qubit.NewState(1, "10")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.InvCAdd(qsim, control[0], a, b, carry[0])
		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvCAdd_superposition(t *testing.T) {
	cases := []struct {
		name    string
		control string
		want    []qubit.State
	}{
		{
			name:    "control in superposition",
			control: "+",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "001", "100", "0"), // unchanged
				qubit.NewState(1/math.Sqrt2, "1", "001", "011", "0"), // 4 - 1 = 3
			},
		},
		{
			name:    "relative phase is preserved",
			control: "-",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "001", "100", "0"),
				qubit.NewState(-1/math.Sqrt2, "1", "001", "011", "0"),
			},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From("001")
		b := qsim.From("100")
		carry := qsim.Zero()

		F.InvCAdd(qsim, control[0], a, b, carry)
		if got := q.Trunc(qsim.State(control[0], a, b, carry)); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvCAdd_roundTrip(t *testing.T) {
	cases := []struct {
		name    string
		control string
		a       string
		b       string
		carry   string
		want    []qubit.State
	}{
		{
			name:    "addition with overflow",
			control: "1",
			a:       "001",
			b:       "111",
			carry:   "0",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("10011110")
				return qsim.State()
			}(),
		},
		{
			name:    "control and inputs in superposition",
			control: "-",
			a:       "0-",
			b:       "+1",
			carry:   "0",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("-0-+10")
				return qsim.State()
			}(),
		},
		{
			name:    "carry in superposition",
			control: "+",
			a:       "01",
			b:       "10",
			carry:   "+",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("+0110+")
				return qsim.State()
			}(),
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		F.CAdd(qsim, control[0], a, b, carry[0])
		F.InvCAdd(qsim, control[0], a, b, carry[0])
		if got := q.Trunc(qsim.State()); !qubit.Equal(got, q.Trunc(c.want)) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModAdd(t *testing.T) {
	cases := []struct {
		name    string
		a       int
		N       int
		control string
		target  string
		want    []qubit.State
	}{
		{
			name:    "control zero",
			a:       3,
			N:       5,
			control: "0",
			target:  "0100",
			want:    []qubit.State{qubit.NewState(1, "00100000000")},
		},
		{
			name:    "zero plus zero",
			a:       0,
			N:       5,
			control: "1",
			target:  "0000",
			want:    []qubit.State{qubit.NewState(1, "10000000000")},
		},
		{
			name:    "zero addend",
			a:       0,
			N:       5,
			control: "1",
			target:  "0100",
			want:    []qubit.State{qubit.NewState(1, "10100000000")},
		},
		{
			name:    "sum below modulus",
			a:       1,
			N:       5,
			control: "1",
			target:  "0010",
			want:    []qubit.State{qubit.NewState(1, "10011000000")},
		},
		{
			name:    "sum equals modulus",
			a:       1,
			N:       5,
			control: "1",
			target:  "0100",
			want:    []qubit.State{qubit.NewState(1, "10000000000")},
		},
		{
			name:    "sum above modulus",
			a:       3,
			N:       5,
			control: "1",
			target:  "0100",
			want:    []qubit.State{qubit.NewState(1, "10010000000")},
		},
		{
			name:    "sum uses leading scratch bit",
			a:       14,
			N:       15,
			control: "1",
			target:  "01110",
			want:    []qubit.State{qubit.NewState(1, "1011010000000")},
		},
		{
			name:    "power of two modulus",
			a:       3,
			N:       4,
			control: "1",
			target:  "0011",
			want:    []qubit.State{qubit.NewState(1, "10010000000")},
		},
		{
			name:    "small modulus",
			a:       1,
			N:       2,
			control: "1",
			target:  "001",
			want:    []qubit.State{qubit.NewState(1, "100000000")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		target := qsim.From(c.target)

		// workspace
		work := qsim.Zeros(len(target))
		carry := qsim.Zero()
		underflow := qsim.Zero()

		F.CModAdd(qsim, c.a, c.N, control[0], target, work, carry, underflow)

		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModAdd_superposition(t *testing.T) {
	cases := []struct {
		name    string
		control string
		target  string
		want    []qubit.State
	}{
		{
			name:    "control in superposition",
			control: "+",
			target:  "0100",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "0100", "0000", "0", "0"),
				qubit.NewState(1/math.Sqrt2, "1", "0010", "0000", "0", "0"), // (4 + 3) mod 5 = 2
			},
		},
		{
			name:    "control relative phase is preserved",
			control: "-",
			target:  "0100",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "0100", "0000", "0", "0"),
				qubit.NewState(-1/math.Sqrt2, "1", "0010", "0000", "0", "0"),
			},
		},
		{
			name:    "reduced and unreduced branches",
			control: "1",
			target:  "00-0", // (|0> - |2>) / sqrt(2)
			want: []qubit.State{
				qubit.NewState(-1/math.Sqrt2, "1", "0000", "0000", "0", "0"), // (2 + 3) mod 5 = 0
				qubit.NewState(1/math.Sqrt2, "1", "0011", "0000", "0", "0"),  // (0 + 3) mod 5 = 3
			},
		},
		{
			name:    "control zero preserves target superposition",
			control: "0",
			target:  "00-0",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "0000", "0000", "0", "0"),
				qubit.NewState(-1/math.Sqrt2, "0", "0010", "0000", "0", "0"),
			},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		target := qsim.From(c.target)

		// workspace
		work := qsim.Zeros(4)
		carry := qsim.Zero()
		underflow := qsim.Zero()

		F.CModAdd(qsim, 3, 5, control[0], target, work, carry, underflow)
		if got := q.Trunc(qsim.State(control[0], target, work, carry, underflow)); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModMulAdd(t *testing.T) {
	cases := []struct {
		name    string
		a       int
		N       int
		control string
		source  string
		target  string
		want    []qubit.State
	}{
		{
			name:    "control zero",
			a:       2,
			N:       5,
			control: "0",
			source:  "010",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "001000010000000")},
		},
		{
			name:    "zero multiplier",
			a:       0,
			N:       5,
			control: "1",
			source:  "010",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "101000010000000")},
		},
		{
			name:    "zero source",
			a:       2,
			N:       5,
			control: "1",
			source:  "000",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "100000010000000")},
		},
		{
			name:    "accumulate without wrapping",
			a:       2,
			N:       5,
			control: "1",
			source:  "001",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "100100110000000")},
		},
		{
			name:    "sum equals modulus",
			a:       2,
			N:       5,
			control: "1",
			source:  "010",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "101000000000000")},
		},
		{
			name:    "sum exceeds modulus",
			a:       2,
			N:       5,
			control: "1",
			source:  "011",
			target:  "0001",
			want:    []qubit.State{qubit.NewState(1, "101100100000000")},
		},
		{
			name:    "small modulus",
			a:       2,
			N:       3,
			control: "1",
			source:  "10",
			target:  "010",
			want:    []qubit.State{qubit.NewState(1, "110000000000")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		source := qsim.From(c.source)
		target := qsim.From(c.target)

		// workspace
		work := qsim.Zeros(len(target))
		carry := qsim.Zero()
		underflow := qsim.Zero()
		mulControl := qsim.Zero()

		F.CModMulAdd(qsim, c.a, c.N, control[0], source, target, work, carry, underflow, mulControl)
		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestInvCModMulAdd_roundTrip(t *testing.T) {
	cases := []struct {
		name    string
		control string
		source  string
		target  string
		want    []qubit.State
	}{
		{
			name:    "accumulation with wrapping",
			control: "1",
			source:  "011",
			target:  "0001",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("10110001")
				qsim.Zeros(7)
				return qsim.State()
			}(),
		},
		{
			name:    "control zero",
			control: "0",
			source:  "011",
			target:  "0001",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("00110001")
				qsim.Zeros(7)
				return qsim.State()
			}(),
		},
		{
			name:    "superposition with relative phase",
			control: "-",
			source:  "00-",
			target:  "000+",
			want: func() []qubit.State {
				qsim := q.New()
				qsim.From("-00-000+")
				qsim.Zeros(7)
				return qsim.State()
			}(),
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		source := qsim.From(c.source)
		target := qsim.From(c.target)

		// workspace
		work := qsim.Zeros(4)
		carry := qsim.Zero()
		underflow := qsim.Zero()
		mulControl := qsim.Zero()

		F.CModMulAdd(qsim, 2, 5, control[0], source, target, work, carry, underflow, mulControl)
		F.InvCModMulAdd(qsim, 2, 5, control[0], source, target, work, carry, underflow, mulControl)

		if got := q.Trunc(qsim.State()); !qubit.Equal(got, q.Trunc(c.want)) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModMul(t *testing.T) {
	cases := []struct {
		name    string
		a       int
		N       int
		control string
		target  string
		want    []qubit.State
	}{
		{
			name:    "control zero",
			a:       2,
			N:       5,
			control: "0",
			target:  "100",
			want:    []qubit.State{qubit.NewState(1, "010000000000000")},
		},
		{
			name:    "zero target",
			a:       2,
			N:       5,
			control: "1",
			target:  "000",
			want:    []qubit.State{qubit.NewState(1, "100000000000000")},
		},
		{
			name:    "identity multiplier",
			a:       1,
			N:       5,
			control: "1",
			target:  "100",
			want:    []qubit.State{qubit.NewState(1, "110000000000000")},
		},
		{
			name:    "non self inverse multiplier",
			a:       2,
			N:       5,
			control: "1",
			target:  "100",
			want:    []qubit.State{qubit.NewState(1, "101100000000000")},
		},
		{
			name:    "another inverse",
			a:       3,
			N:       5,
			control: "1",
			target:  "011",
			want:    []qubit.State{qubit.NewState(1, "110000000000000")},
		},
		{
			name:    "small modulus",
			a:       2,
			N:       3,
			control: "1",
			target:  "10",
			want:    []qubit.State{qubit.NewState(1, "101000000000")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		target := qsim.From(c.target)

		// workspace
		product := qsim.Zeros(len(target) + 1)
		work := qsim.Zeros(len(target) + 1)
		carry := qsim.Zero()
		underflow := qsim.Zero()
		mulControl := qsim.Zero()

		if err := F.CModMul(qsim, c.a, c.N, control[0], target, product, work, carry, underflow, mulControl); err != nil {
			t.Errorf("%s: error: %v", c.name, err)
			continue
		}

		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModExp2(t *testing.T) {
	cases := []struct {
		name    string
		j       int
		control string
		want    []qubit.State
	}{
		{
			name:    "control zero",
			j:       0,
			control: "0",
			want:    []qubit.State{qubit.NewState(1, "001000000000000")},
		},
		{
			name:    "first power",
			j:       0,
			control: "1",
			want:    []qubit.State{qubit.NewState(1, "110000000000000")},
		},
		{
			name:    "squared power",
			j:       1,
			control: "1",
			want:    []qubit.State{qubit.NewState(1, "101100000000000")},
		},
		{
			name:    "identity power",
			j:       2,
			control: "1",
			want:    []qubit.State{qubit.NewState(1, "101000000000000")},
		},
		{
			name:    "larger exponent",
			j:       6,
			control: "1",
			want:    []qubit.State{qubit.NewState(1, "101000000000000")},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		target := qsim.From("010")

		// workspace
		product := qsim.Zeros(4)
		work := qsim.Zeros(4)
		carry := qsim.Zero()
		underflow := qsim.Zero()
		mulControl := qsim.Zero()

		if err := F.CModExp2(qsim, 2, c.j, 5, control[0], target, product, work, carry, underflow, mulControl); err != nil {
			t.Errorf("%s: error: %v", c.name, err)
			continue
		}

		if got := q.Trunc(qsim.State()); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestCModExp2_superposition(t *testing.T) {
	cases := []struct {
		name    string
		control string
		target  string
		want    []qubit.State
	}{
		{
			name:    "control in superposition with relative phase",
			control: "-",
			target:  "010",
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "0", "010", "0000", "0000", "0", "0", "0"),
				qubit.NewState(-1/math.Sqrt2, "1", "100", "0000", "0000", "0", "0", "0"),
			},
		},
		{
			name:    "target in superposition with relative phase",
			control: "1",
			target:  "0-0", // (|0> - |2>) / sqrt(2)
			want: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "1", "000", "0000", "0000", "0", "0", "0"),
				qubit.NewState(-1/math.Sqrt2, "1", "100", "0000", "0000", "0", "0", "0"),
			},
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		target := qsim.From(c.target)

		// workspace
		product := qsim.Zeros(4)
		work := qsim.Zeros(4)
		carry := qsim.Zero()
		underflow := qsim.Zero()
		mulControl := qsim.Zero()

		if err := F.CModExp2(qsim, 2, 0, 5, control[0], target, product, work, carry, underflow, mulControl); err != nil {
			t.Errorf("%s: error: %v", c.name, err)
			continue
		}

		if got := q.Trunc(qsim.State(control[0], target, product, work, carry, underflow, mulControl)); !qubit.Equal(got, q.Trunc(c.want)) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}
