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

// EqualUpToGlobalPhase returns true if s equals v up to global phase.
// Both states must be normalized and have matching basis labels in the same order.
// The tolerances apply to the absolute value of the inner product.
func EqualUpToGlobalPhase(s, v []State, tol ...float64) bool {
	if len(s) != len(v) {
		return false
	}

	var dot complex128
	for i := range s {
		if !slices.Equal(s[i].binaryString, v[i].binaryString) {
			return false
		}

		dot += s[i].amp * cmplx.Conj(v[i].amp)
	}

	return epsilon.IsOneF64(cmplx.Abs(dot), tol...)
}
