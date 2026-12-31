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
	if !slices.Equal(s.binaryString, v.binaryString) {
		return false
	}

	return epsilon.IsClose(s.amp, v.amp, tol...)
}

// Equal returns true if s and v are equal.
func Equal(s, v []State, tol ...float64) bool {
	return slices.EqualFunc(s, v, func(a, b State) bool {
		return a.Equal(b, tol...)
	})
}

// Equivalent returns true if s and v are equal up to a global phase.
// Both states must be normalized and have matching basis labels in the same order.
// Amplitudes are compared first as given, then after aligning the global
// phase using the inner product. Tolerances apply to each amplitude.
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

	// Phase alignment can increase the error of an individual amplitude.
	if slices.EqualFunc(a, b, func(x, y T) bool {
		return epsilon.IsClose(amp(x), amp(y), tol...)
	}) {
		return true
	}

	// The phase of <b|a> minimizes the L2 distance between a and phase*b.
	var phase complex128
	for i := range a {
		phase += amp(a[i]) * cmplx.Conj(amp(b[i]))
	}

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
