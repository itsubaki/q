package qubit_test

import (
	"fmt"
	"math"
	"math/cmplx"
	"testing"

	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/qubit"
)

func ExampleState() {
	s := qubit.NewState(complex(1, 0), []string{
		"0100",
		"1010",
		"1000",
	}...)

	fmt.Println(s.BinaryString(), s.Amplitude(), s.Probability())
	fmt.Println(s.String())

	// Output:
	// [0100 1010 1000] (1+0i) 1
	// [0100 1010 1000] ( 1.0000 0.0000i): 1.0000
}

func ExampleEquivalent() {
	a := qubit.Plus().State()
	b := qubit.New(vector.New(1i, 1i)).State()

	fmt.Println(qubit.Equal(a, b))
	fmt.Println(qubit.Equivalent(a, b))

	// Output:
	// false
	// true
}

func TestState_Equal(t *testing.T) {
	cases := []struct {
		s    qubit.State
		v    qubit.State
		want bool
	}{
		{
			s:    qubit.NewState(complex(1, 0)),
			v:    qubit.State{},
			want: false,
		},
		{
			s:    qubit.NewState(complex(1, 0), "001"),
			v:    qubit.NewState(complex(1, 0), "100"),
			want: false,
		},
		{
			s:    qubit.NewState(complex(0, 1), "001"),
			v:    qubit.NewState(complex(1, 0), "001"),
			want: false,
		},
		{
			s:    qubit.NewState(complex(1, 0), "001", "010"),
			v:    qubit.NewState(complex(1, 0), "001"),
			want: false,
		},
		{
			s:    qubit.NewState(complex(1, 0), "001", "010"),
			v:    qubit.NewState(complex(1, 0), "001", "010"),
			want: true,
		},
	}

	for _, c := range cases {
		got := c.s.Equal(c.v)
		if got != c.want {
			t.Errorf("%v.Equal(%v) = %v, want %v", c.s, c.v, got, c.want)
		}
	}
}

func TestEqual(t *testing.T) {
	cases := []struct {
		name string
		s    []qubit.State
		v    []qubit.State
		tol  []float64
		want bool
	}{
		{
			name: "empty states",
			s:    []qubit.State{},
			v:    []qubit.State{},
			want: true,
		},
		{
			name: "different lengths",
			s:    []qubit.State{{}},
			v:    []qubit.State{{}, {}},
			want: false,
		},
		{
			name: "different basis sizes",
			s: []qubit.State{
				qubit.NewState(1, "000"),
			},
			v: []qubit.State{
				qubit.NewState(1/math.Sqrt2, "000"),
				qubit.NewState(1/math.Sqrt2, "111"),
			},
			want: false,
		},
		{
			name: "global phase",
			s: []qubit.State{
				qubit.NewState(complex(1, 0), "000"),
			},
			v: []qubit.State{
				qubit.NewState(complex(0, 1), "000"),
			},
			want: false,
		},
		{
			name: "within absolute tolerance",
			s:    []qubit.State{qubit.NewState(0, "0")},
			v:    []qubit.State{qubit.NewState(1e-4, "0")},
			tol:  []float64{1e-3, 0},
			want: true,
		},
		{
			name: "outside relative tolerance",
			s:    []qubit.State{qubit.NewState(0, "0")},
			v:    []qubit.State{qubit.NewState(1e-4, "0")},
			tol:  []float64{0, 1e-3},
			want: false,
		},
		{
			name: "small Z rotation",
			s:    qubit.Plus().State(),
			v: qubit.Plus().
				RZ(1.5e-5, 0).
				State(),
			want: true,
		},
		{
			name: "uneven phase errors within tolerance",
			s:    qubit.Pluses(2).State(),
			v:    qubit.New(vector.New(1+8e-6i, 1+8e-6i, 1+8e-6i, 1-8e-6i)).State(),
			want: true,
		},
		{
			name: "global phase and small Z rotation",
			s:    qubit.Plus().State(),
			v: qubit.Plus().
				RZ(1.5e-5, 0).
				Apply(gate.I().Mul(1i)).
				State(),
			want: false,
		},
	}

	for _, c := range cases {
		got := qubit.Equal(c.s, c.v, c.tol...)
		if got != c.want {
			t.Errorf("%s: qubit.Equal(%v, %v, %v) = %v, want %v", c.name, c.s, c.v, c.tol, got, c.want)
		}

		if got := qubit.Equal(c.v, c.s, c.tol...); got != c.want {
			t.Errorf("%s: qubit.Equal(%v, %v, %v) = %v, want %v", c.name, c.v, c.s, c.tol, got, c.want)
		}
	}
}

func TestEquivalent(t *testing.T) {
	cases := []struct {
		name string
		s    []qubit.State
		v    []qubit.State
		tol  []float64
		want bool
	}{
		{
			name: "different lengths",
			s:    []qubit.State{qubit.NewState(0.5)},
			v:    []qubit.State{},
			want: false,
		},
		{
			name: "identical states",
			s:    []qubit.State{qubit.NewState(complex(1, 0))},
			v:    []qubit.State{qubit.NewState(complex(1, 0))},
			want: true,
		},
		{
			name: "global phase",
			s:    []qubit.State{qubit.NewState(complex(1, 0))},
			v:    []qubit.State{qubit.NewState(complex(0, 1))},
			want: true,
		},
		{
			name: "orthogonal basis states",
			s:    qubit.Zero().State(),
			v:    qubit.One().State(),
			want: false,
		},
		{
			name: "different register boundaries",
			s:    []qubit.State{qubit.NewState(1, "0", "0")},
			v:    []qubit.State{qubit.NewState(1, "00")},
			want: false,
		},
		{
			name: "global phase on a superposition",
			s:    qubit.Plus().State(),
			v: []qubit.State{
				qubit.NewState(complex(0, 1/math.Sqrt2), "0"),
				qubit.NewState(complex(0, 1/math.Sqrt2), "1"),
			},
			want: true,
		},
		{
			name: "relative phase",
			s:    qubit.Plus().State(),
			v:    qubit.Minus().State(),
			want: false,
		},
		{
			name: "different peak amplitudes",
			s:    qubit.New(vector.New(1.000002, 1, 1, 1)).State(),
			v:    qubit.New(vector.New(1, 1.000001+8e-6i, 1-8e-6i, 1)).State(),
			want: true,
		},
		{
			name: "outside default tolerance",
			s:    qubit.Zero().State(),
			v: []qubit.State{
				qubit.NewState(complex(0, math.Sqrt(1-1e-6)), "0"),
				qubit.NewState(1e-3, "1"),
			},
			want: false,
		},
		{
			name: "within absolute tolerance",
			s:    qubit.Zero().State(),
			v: []qubit.State{
				qubit.NewState(complex(0, math.Sqrt(1-1e-6)), "0"),
				qubit.NewState(1e-3, "1"),
			},
			tol:  []float64{1e-3, 0},
			want: true,
		},
		{
			name: "small Z rotation",
			s:    qubit.Plus().State(),
			v: qubit.Plus().
				RZ(1.5e-5, 0).
				State(),
			want: true,
		},
		{
			name: "uneven phase errors within tolerance",
			s:    qubit.Pluses(2).State(),
			v:    qubit.New(vector.New(1+8e-6i, 1+8e-6i, 1+8e-6i, 1-8e-6i)).State(),
			want: true,
		},
		{
			name: "global phase and small Z rotation",
			s:    qubit.Plus().State(),
			v: qubit.Plus().
				RZ(1.5e-5, 0).
				Apply(gate.I().Mul(1i)).
				State(),
			want: true,
		},
	}

	for _, c := range cases {
		got := qubit.Equivalent(c.s, c.v, c.tol...)
		if got != c.want {
			t.Errorf("%s: qubit.Equivalent(%v, %v, %v) = %v, want %v", c.name, c.s, c.v, c.tol, got, c.want)
		}

		if got := qubit.Equivalent(c.v, c.s, c.tol...); got != c.want {
			t.Errorf("%s: qubit.Equivalent(%v, %v, %v) = %v, want %v", c.name, c.v, c.s, c.tol, got, c.want)
		}
	}
}

func TestEquivalent_globalPhase(t *testing.T) {
	cases := []struct {
		name   string
		a, b   *qubit.Qubit
		phases []complex128
		tol    []float64
		want   bool
	}{
		{
			name:   "small relative phase within tolerance",
			a:      qubit.New(vector.New(3, 1)),
			b:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			phases: []complex128{1, -1, 1i, -1i, cmplx.Rect(1, 0.7)},
			want:   true,
		},
		{
			name:   "relative phase outside tolerance",
			a:      qubit.New(vector.New(3, 1)),
			b:      qubit.New(vector.New(3, 1)).RZ(2.4e-5, 0),
			phases: []complex128{1, -1, 1i, -1i, cmplx.Rect(1, 0.7)},
			want:   false,
		},
		{
			name:   "exact quarter turns",
			a:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			b:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			phases: []complex128{-1, 1i, -1i},
			tol:    []float64{0},
			want:   true,
		},
	}

	for _, c := range cases {
		for _, phase := range c.phases {
			a := c.a.State()
			b := c.b.Clone().
				Apply(gate.I().Mul(phase)).
				State()

			if got := qubit.Equivalent(a, b, c.tol...); got != c.want {
				t.Errorf("%s: phase=%v, qubit.Equivalent(%v, %v, %v) = %v, want %v", c.name, phase, a, b, c.tol, got, c.want)
			}

			if got := qubit.Equivalent(b, a, c.tol...); got != c.want {
				t.Errorf("%s: phase=%v, qubit.Equivalent(%v, %v, %v) = %v, want %v", c.name, phase, b, a, c.tol, got, c.want)
			}
		}
	}
}
