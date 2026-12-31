package eigen

import "github.com/itsubaki/q/math/epsilon"

type jacobiOptions struct {
	Sweeps int
	ATol   float64
	RTol   float64
}

func DefaultJacobiOptions() jacobiOptions {
	return jacobiOptions{
		Sweeps: 100,
		ATol:   0,
		RTol:   epsilon.MachineEpsilon,
	}
}

type JacobiOption func(*jacobiOptions)

func WithSweeps(sweeps int) JacobiOption {
	return func(opts *jacobiOptions) {
		opts.Sweeps = sweeps
	}
}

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
