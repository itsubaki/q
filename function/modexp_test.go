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
