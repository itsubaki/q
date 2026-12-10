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
	for _, s := range qsim.State(control, a, b, carry) {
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
	for _, s := range qsim.State(control, a, b, carry) {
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
	for _, s := range qsim.State(control, target, work, carry, underflow) {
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
	for _, s := range qsim.State(control, source, target, work, carry, underflow, mulControl) {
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
	for _, s := range qsim.State(control, source, target, work, carry, underflow, mulControl) {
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

	for _, s := range qsim.State(control, target, product, work, carry, underflow, mulControl) {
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

	for _, s := range qsim.State(control, target, product, work, carry, underflow, mulControl) {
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
		want    string // control, a, b, carry after controlled addition
	}{
		{
			name:    "control zero",
			control: "0",
			a:       "001",
			b:       "011",
			carry:   "0",
			want:    "00010110",
		},
		{
			name:    "control zero with carry in",
			control: "0",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    "001011",
		},
		{
			name:    "zero plus zero",
			control: "1",
			a:       "0",
			b:       "0",
			carry:   "0",
			want:    "1000",
		},
		{
			name:    "one plus zero",
			control: "1",
			a:       "1",
			b:       "0",
			carry:   "0",
			want:    "1110",
		},
		{
			name:    "one bit overflow",
			control: "1",
			a:       "1",
			b:       "1",
			carry:   "0",
			want:    "1100",
		},
		{
			name:    "one plus three",
			control: "1",
			a:       "001",
			b:       "011",
			carry:   "0",
			want:    "10011000",
		},
		{
			name:    "three bit overflow",
			control: "1",
			a:       "001",
			b:       "111",
			carry:   "0",
			want:    "10010000",
		},
		{
			name:    "carry in",
			control: "1",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    "101111",
		},
		{
			name:    "empty registers",
			control: "1",
			a:       "",
			b:       "",
			carry:   "0",
			want:    "10",
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		want := q.New()
		want.From(c.want)

		F.CAdd(qsim, control[0], a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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
		if got := qsim.State(control[0], a, b, carry); !qubit.Equal(got, c.want) {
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
		want    string // control, a, b, carry after controlled subtraction
	}{
		{
			name:    "control zero",
			control: "0",
			a:       "001",
			b:       "100",
			carry:   "0",
			want:    "00011000",
		},
		{
			name:    "control zero with carry in",
			control: "0",
			a:       "01",
			b:       "11",
			carry:   "1",
			want:    "001111",
		},
		{
			name:    "one minus one",
			control: "1",
			a:       "1",
			b:       "1",
			carry:   "0",
			want:    "1100",
		},
		{
			name:    "one bit underflow",
			control: "1",
			a:       "1",
			b:       "0",
			carry:   "0",
			want:    "1110",
		},
		{
			name:    "four minus one",
			control: "1",
			a:       "001",
			b:       "100",
			carry:   "0",
			want:    "10010110",
		},
		{
			name:    "three bit underflow",
			control: "1",
			a:       "001",
			b:       "000",
			carry:   "0",
			want:    "10011110",
		},
		{
			name:    "carry in",
			control: "1",
			a:       "01",
			b:       "11",
			carry:   "1",
			want:    "101011",
		},
		{
			name:    "carry in with underflow",
			control: "1",
			a:       "01",
			b:       "01",
			carry:   "1",
			want:    "101111",
		},
		{
			name:    "empty registers",
			control: "1",
			a:       "",
			b:       "",
			carry:   "0",
			want:    "10",
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		want := q.New()
		want.From(c.want)

		F.InvCAdd(qsim, control[0], a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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
		if got := qsim.State(control[0], a, b, carry); !qubit.Equal(got, c.want) {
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
	}{
		{
			name:    "addition with overflow",
			control: "1",
			a:       "001",
			b:       "111",
			carry:   "0",
		},
		{
			name:    "control and inputs in superposition",
			control: "-",
			a:       "0-",
			b:       "+1",
			carry:   "0",
		},
		{
			name:    "carry in superposition",
			control: "+",
			a:       "01",
			b:       "10",
			carry:   "+",
		},
	}

	for _, c := range cases {
		qsim := q.New()
		control := qsim.From(c.control)
		a := qsim.From(c.a)
		b := qsim.From(c.b)
		carry := qsim.From(c.carry)

		want := q.New()
		want.From(c.control + c.a + c.b + c.carry)

		F.CAdd(qsim, control[0], a, b, carry[0])
		F.InvCAdd(qsim, control[0], a, b, carry[0])
		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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
		want    string
	}{
		{
			name:    "control zero",
			a:       3,
			N:       5,
			control: "0",
			target:  "0100",
			want:    "0100",
		},
		{
			name:    "zero plus zero",
			a:       0,
			N:       5,
			control: "1",
			target:  "0000",
			want:    "0000",
		},
		{
			name:    "zero addend",
			a:       0,
			N:       5,
			control: "1",
			target:  "0100",
			want:    "0100",
		},
		{
			name:    "sum below modulus",
			a:       1,
			N:       5,
			control: "1",
			target:  "0010",
			want:    "0011",
		},
		{
			name:    "sum equals modulus",
			a:       1,
			N:       5,
			control: "1",
			target:  "0100",
			want:    "0000",
		},
		{
			name:    "sum above modulus",
			a:       3,
			N:       5,
			control: "1",
			target:  "0100",
			want:    "0010",
		},
		{
			name:    "sum uses leading scratch bit",
			a:       14,
			N:       15,
			control: "1",
			target:  "01110",
			want:    "01101",
		},
		{
			name:    "power of two modulus",
			a:       3,
			N:       4,
			control: "1",
			target:  "0011",
			want:    "0010",
		},
		{
			name:    "small modulus",
			a:       1,
			N:       2,
			control: "1",
			target:  "001",
			want:    "000",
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

		want := q.New()
		want.From(c.control + c.want)
		want.Zeros(len(target) + 2) // work, carry, underflow

		F.CModAdd(qsim, c.a, c.N, control[0], target, work, carry, underflow)

		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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
		if got := qsim.State(control[0], target, work, carry, underflow); !qubit.Equal(got, c.want) {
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
		want    string
	}{
		{
			name:    "control zero",
			a:       2,
			N:       5,
			control: "0",
			source:  "010",
			target:  "0001",
			want:    "0001",
		},
		{
			name:    "zero multiplier",
			a:       0,
			N:       5,
			control: "1",
			source:  "010",
			target:  "0001",
			want:    "0001",
		},
		{
			name:    "zero source",
			a:       2,
			N:       5,
			control: "1",
			source:  "000",
			target:  "0001",
			want:    "0001",
		},
		{
			name:    "accumulate without wrapping",
			a:       2,
			N:       5,
			control: "1",
			source:  "001",
			target:  "0001",
			want:    "0011",
		},
		{
			name:    "sum equals modulus",
			a:       2,
			N:       5,
			control: "1",
			source:  "010",
			target:  "0001",
			want:    "0000",
		},
		{
			name:    "sum exceeds modulus",
			a:       2,
			N:       5,
			control: "1",
			source:  "011",
			target:  "0001",
			want:    "0010",
		},
		{
			name:    "small modulus",
			a:       2,
			N:       3,
			control: "1",
			source:  "10",
			target:  "010",
			want:    "000",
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

		want := q.New()
		want.From(c.control + c.source + c.want)
		want.Zeros(len(work) + 3)

		F.CModMulAdd(qsim, c.a, c.N, control[0], source, target, work, carry, underflow, mulControl)
		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
		}
	}
}

func TestInvCModMulAdd_roundTrip(t *testing.T) {
	cases := []struct {
		name    string
		control string
		source  string
		target  string
	}{
		{
			name:    "accumulation with wrapping",
			control: "1",
			source:  "011",
			target:  "0001",
		},
		{
			name:    "control zero",
			control: "0",
			source:  "011",
			target:  "0001",
		},
		{
			name:    "superposition with relative phase",
			control: "-",
			source:  "00-",
			target:  "000+",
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

		want := q.New()
		want.From(c.control + c.source + c.target)
		want.Zeros(7)

		F.CModMulAdd(qsim, 2, 5, control[0], source, target, work, carry, underflow, mulControl)
		F.InvCModMulAdd(qsim, 2, 5, control[0], source, target, work, carry, underflow, mulControl)

		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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
		want    string
	}{
		{
			name:    "control zero",
			a:       2,
			N:       5,
			control: "0",
			target:  "100",
			want:    "100",
		},
		{
			name:    "zero target",
			a:       2,
			N:       5,
			control: "1",
			target:  "000",
			want:    "000",
		},
		{
			name:    "identity multiplier",
			a:       1,
			N:       5,
			control: "1",
			target:  "100",
			want:    "100",
		},
		{
			name:    "non self inverse multiplier",
			a:       2,
			N:       5,
			control: "1",
			target:  "100",
			want:    "011",
		},
		{
			name:    "another inverse",
			a:       3,
			N:       5,
			control: "1",
			target:  "011",
			want:    "100",
		},
		{
			name:    "small modulus",
			a:       2,
			N:       3,
			control: "1",
			target:  "10",
			want:    "01",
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

		want := q.New()
		want.From(c.control + c.want)
		want.Zeros(len(product) + len(work) + 3)

		if err := F.CModMul(qsim, c.a, c.N, control[0], target, product, work, carry, underflow, mulControl); err != nil {
			t.Errorf("%s: error: %v", c.name, err)
			continue
		}

		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
		}
	}
}

func TestCModExp2(t *testing.T) {
	cases := []struct {
		name    string
		j       int
		control string
		want    string
	}{
		{
			name:    "control zero",
			j:       0,
			control: "0",
			want:    "010",
		},
		{
			name:    "first power",
			j:       0,
			control: "1",
			want:    "100",
		},
		{
			name:    "squared power",
			j:       1,
			control: "1",
			want:    "011",
		},
		{
			name:    "identity power",
			j:       2,
			control: "1",
			want:    "010",
		},
		{
			name:    "larger exponent",
			j:       6,
			control: "1",
			want:    "010",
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

		want := q.New()
		want.From(c.control + c.want)
		want.Zeros(11)

		if err := F.CModExp2(qsim, 2, c.j, 5, control[0], target, product, work, carry, underflow, mulControl); err != nil {
			t.Errorf("%s: error: %v", c.name, err)
			continue
		}

		if got := qsim.State(); !qubit.Equal(got, want.State()) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, want.State())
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

		if got := qsim.State(control[0], target, product, work, carry, underflow, mulControl); !qubit.Equal(got, c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}
