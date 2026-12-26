package qubit_test

import (
	"fmt"
	"math"
	"testing"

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
		s    []qubit.State
		v    []qubit.State
		want bool
	}{
		{
			s:    []qubit.State{},
			v:    []qubit.State{},
			want: true,
		},
		{
			s:    []qubit.State{{}},
			v:    []qubit.State{{}, {}},
			want: false,
		},
		{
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
			s: []qubit.State{
				qubit.NewState(complex(1, 0), "000"),
			},
			v: []qubit.State{
				qubit.NewState(complex(0, 1), "000"),
			},
			want: false,
		},
	}

	for _, c := range cases {
		got := qubit.Equal(c.s, c.v)
		if got != c.want {
			t.Errorf("qubit.Equal(%v, %v) = %v, want %v", c.s, c.v, got, c.want)
		}
	}
}

func TestEqualTolerance(t *testing.T) {
	a := []qubit.State{qubit.NewState(0, "0")}
	b := []qubit.State{qubit.NewState(1e-4, "0")}

	if !qubit.Equal(a, b, 1e-3, 0) {
		t.Error("expected equality within absolute tolerance")
	}

	if qubit.Equal(a, b, 0, 1e-3) {
		t.Error("relative tolerance alone should not match zero")
	}
}

func TestEquivalent(t *testing.T) {
	cases := []struct {
		s    []qubit.State
		v    []qubit.State
		want bool
	}{
		{
			s:    []qubit.State{qubit.NewState(0.5)},
			v:    []qubit.State{},
			want: false,
		},
		{
			s:    []qubit.State{qubit.NewState(complex(1, 0))},
			v:    []qubit.State{qubit.NewState(complex(1, 0))},
			want: true,
		},
		{
			s:    []qubit.State{qubit.NewState(complex(1, 0))},
			v:    []qubit.State{qubit.NewState(complex(0, 1))},
			want: true,
		},
		{
			s:    qubit.Zero().State(),
			v:    qubit.One().State(),
			want: false,
		},
		{
			s:    []qubit.State{qubit.NewState(1, "0", "0")},
			v:    []qubit.State{qubit.NewState(1, "00")},
			want: false,
		},
		{
			s: qubit.Plus().State(),
			v: []qubit.State{
				qubit.NewState(complex(0, 1/math.Sqrt2), "0"),
				qubit.NewState(complex(0, 1/math.Sqrt2), "1"),
			},
			want: true,
		},
		{
			s:    qubit.Plus().State(),
			v:    qubit.Minus().State(),
			want: false,
		},
	}

	for _, c := range cases {
		got := qubit.Equivalent(c.s, c.v)
		if got != c.want {
			t.Errorf("qubit.Equivalent(%v, %v) = %v, want %v", c.s, c.v, got, c.want)
		}
	}
}

func TestEquivalentTolerance(t *testing.T) {
	s := []qubit.State{
		qubit.NewState(1, "0"),
		qubit.NewState(0, "1"),
	}

	v := []qubit.State{
		qubit.NewState(complex(0, math.Sqrt(1-1e-6)), "0"),
		qubit.NewState(1e-3, "1"),
	}

	if qubit.Equivalent(s, v) {
		t.Error("unexpected equivalence at default tolerance")
	}

	if !qubit.Equivalent(s, v, 1e-3, 0) {
		t.Error("expected equivalence within absolute tolerance")
	}
}
