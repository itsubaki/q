package qubit

import (
	"cmp"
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
// A single phase must bring every pair of amplitudes within tolerance.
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

	// Use zero phase if the amplitudes already match.
	if slices.EqualFunc(a, b, func(x, y T) bool {
		return epsilon.IsClose(amp(x), amp(y), tol...)
	}) {
		return true
	}

	atol, rtol := epsilon.Tol(tol...)
	lo, hi := -math.Pi, math.Pi
	var ref complex128

	type gap struct {
		start float64
		end   float64
	}

	var gaps []gap

	for i := range a {
		x, y := amp(a[i]), amp(b[i])
		r, s := cmplx.Abs(x), cmplx.Abs(y)

		diff := math.Abs(r - s)
		limit := atol + rtol*max(r, s)
		if !(diff <= limit) {
			return false
		}

		if limit >= r+s {
			continue // Every phase works, including when either amplitude is zero.
		}

		// For angular error d, the squared distance is
		// (r-s)^2 + 4*r*s*sin(d/2)^2. Solve for the allowed half-width.
		sinHalf := math.Sqrt((limit-diff)/(2*min(r, s))) * math.Sqrt((limit+diff)/(2*max(r, s)))
		width := 2 * math.Asin(min(1, sinHalf))

		// Center the first arc at zero to preserve small differences near ±π.
		z := mulConj(x/complex(r, 0), y/complex(s, 0))
		if ref == 0 {
			ref = z
			lo, hi = -width, width
			continue
		}

		center := cmplx.Phase(mulConj(z, ref))
		left, right := center-width, center+width
		if left >= -math.Pi && right <= math.Pi {
			lo, hi = max(lo, left), min(hi, right)
			if lo > hi {
				return false
			}

			continue
		}

		// A wrapping arc can rule out the entire remaining interval.
		g := gap{right - 2*math.Pi, left}
		if left < -math.Pi {
			g = gap{right, left + 2*math.Pi}
		}

		if g.start < lo && hi < g.end {
			return false
		}

		gaps = append(gaps, g)
	}

	// Each arc crossing ±π excludes an open gap. Advance the leftmost
	// candidate past those gaps, keeping their endpoints eligible.
	slices.SortFunc(gaps, func(a, b gap) int {
		return cmp.Compare(a.start, b.start)
	})

	for _, g := range gaps {
		if g.start >= lo {
			break
		}

		lo = max(lo, g.end)
	}

	return lo <= hi
}

// mulConj returns x * conj(y). Round both products before subtraction
// so fused multiply-add cannot introduce a phase error for x == ±y.
func mulConj(x, y complex128) complex128 {
	a, b := real(x), imag(x)
	c, d := real(y), imag(y)
	return complex(float64(a*c)+float64(b*d), float64(b*c)-float64(a*d))
}
