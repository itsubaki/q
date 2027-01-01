package svd

import "github.com/itsubaki/q/math/epsilon"

type jacobiOptions struct {
	Sweeps int
	ATol   float64
	RTol   float64
}

// DefaultJacobiOptions returns the default sweep limit and tolerances.
func DefaultJacobiOptions() jacobiOptions {
	return jacobiOptions{
		Sweeps: 100,
		ATol:   0,
		RTol:   epsilon.MachineEpsilon,
	}
}

// JacobiOption configures the one-sided Jacobi algorithm.
type JacobiOption func(*jacobiOptions)

// WithSweeps sets the maximum number of cyclic sweeps.
func WithSweeps(sweeps int) JacobiOption {
	return func(opts *jacobiOptions) {
		opts.Sweeps = sweeps
	}
}

// WithTolerances sets absolute and relative tolerances for column pairs.
// Rotations stop when |a†b| ≤ max(atol², rtol ‖a‖ ‖b‖) for every pair.
// The relative tolerance is at least the input column count times machine
// epsilon. A single argument sets both tolerances.
func WithTolerances(tol ...float64) JacobiOption {
	if len(tol) == 0 {
		return func(opts *jacobiOptions) {}
	}

	return func(opts *jacobiOptions) {
		atol, rtol := epsilon.Tol(tol...)
		opts.ATol = atol
		opts.RTol = rtol
	}
}
