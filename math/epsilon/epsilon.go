package epsilon

import (
	"math"
	"math/cmplx"
)

const (
	AbsTol = 1e-8
	RelTol = 1e-5

	// MachineEpsilon is the gap between 1 and the next larger float64.
	MachineEpsilon = 0x1p-52
)

// Tol returns absolute and relative tolerances from the provided arguments.
// If only one value is provided, both absolute and relative tolerances are set to that value.
func Tol(tol ...float64) (float64, float64) {
	if len(tol) == 0 {
		return AbsTol, RelTol
	}

	if len(tol) == 1 {
		return tol[0], tol[0]
	}

	return tol[0], tol[1]
}

// IsZero returns true if a is close to zero within the given tolerances.
func IsZero(a complex128, tol ...float64) bool {
	return IsClose(a, 0.0, tol...)
}

// IsClose returns true if a and b are close within the given tolerances.
func IsClose(a, b complex128, tol ...float64) bool {
	if cmplx.IsInf(a) || cmplx.IsInf(b) {
		return a == b
	}

	atol, rtol := Tol(tol...)
	diff := cmplx.Abs(a - b)
	scale := math.Max(cmplx.Abs(a), cmplx.Abs(b))
	if math.IsInf(diff, 1) || math.IsInf(scale, 1) {
		// Allow for both subtraction and the magnitude of two components.
		a, b, atol = a/4, b/4, atol/4
		diff = cmplx.Abs(a - b)
		scale = math.Max(cmplx.Abs(a), cmplx.Abs(b))
	}

	return diff <= atol+rtol*scale
}

// IsZeroF64 returns true if a is close to zero within the given tolerances.
func IsZeroF64(a float64, tol ...float64) bool {
	return IsCloseF64(a, 0.0, tol...)
}

// IsOneF64 returns true if a is close to one within the given tolerances.
func IsOneF64(a float64, tol ...float64) bool {
	return IsCloseF64(a, 1.0, tol...)
}

// IsCloseF64 returns true if a and b are close within the given tolerances.
func IsCloseF64(a, b float64, tol ...float64) bool {
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return a == b
	}

	atol, rtol := Tol(tol...)
	diff := math.Abs(a - b)
	if math.IsInf(diff, 1) {
		// Halving finite operands keeps their difference representable.
		a, b, atol = a/2, b/2, atol/2
		diff = math.Abs(a - b)
	}

	return diff <= atol+rtol*math.Max(math.Abs(a), math.Abs(b))
}
