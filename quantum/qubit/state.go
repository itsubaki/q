package qubit

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"

	"github.com/itsubaki/q/math/epsilon"
)

// State is a quantum state.
type State struct {
	prob         float64
	amp          complex128
	binaryString []string
}

// NewState returns a new State.
func NewState(amp complex128, binary ...string) State {
	return State{
		prob:         math.Pow(cmplx.Abs(amp), 2),
		amp:          amp,
		binaryString: binary,
	}
}

// Probability returns the probability of the state.
func (s State) Probability() float64 {
	return s.prob
}

// Amplitude returns the amplitude of the state.
func (s State) Amplitude() complex128 {
	return s.amp
}

// BinaryString returns the binary string representation of the state.
func (s State) BinaryString() []string {
	return s.binaryString
}

// String returns the string representation of the state.
func (s State) String() string {
	x, y, z := real(s.amp), imag(s.amp), s.prob
	if epsilon.IsZeroF64(x) {
		x = 0
	}

	if epsilon.IsZeroF64(y) {
		y = 0
	}

	if epsilon.IsZeroF64(z) {
		z = 0
	}

	return fmt.Sprintf("%v (% .4f% .4fi): %.4f",
		s.binaryString,
		x,
		y,
		z,
	)
}

// Equal returns true if s equals v.
func (s State) Equal(v State, tol ...float64) bool {
	if len(s.binaryString) != len(v.binaryString) {
		return false
	}

	if !slices.Equal(s.binaryString, v.binaryString) {
		return false
	}

	return epsilon.IsClose(s.amp, v.amp, tol...)
}

// Equal returns true if s and v are equal.
func Equal(s, v []State, tol ...float64) bool {
	if len(s) != len(v) {
		return false
	}

	for i := range s {
		if !s[i].Equal(v[i], tol...) {
			return false
		}
	}

	return true
}

// Equivalent returns true if s and v are equal up to a global phase.
// Both states must be normalized and have matching basis labels in the same order.
// The tolerances apply to each amplitude after phase alignment.
func Equivalent(s, v []State, tol ...float64) bool {
	if len(s) != len(v) {
		return false
	}

	for i := range s {
		if !slices.Equal(s[i].binaryString, v[i].binaryString) {
			return false
		}
	}

	return equivalent(s, v, State.Amplitude, tol...)
}

func equivalent[T any](a, b []T, amp func(T) complex128, tol ...float64) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}

	var idx int
	var largest float64
	for i, v := range a {
		if mag := cmplx.Abs(amp(v)); mag > largest {
			idx, largest = i, mag
		}
	}

	phase := amp(a[idx]) * cmplx.Conj(amp(b[idx]))
	if phase == 0 {
		return false
	}
	phase /= complex(cmplx.Abs(phase), 0)

	for i := range a {
		if !epsilon.IsClose(amp(a[i]), phase*amp(b[i]), tol...) {
			return false
		}
	}

	return true
}
