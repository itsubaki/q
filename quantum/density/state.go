package density

import (
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/qubit"
)

// WeightedState is a quantum state with an associated probability.
type WeightedState struct {
	Probability float64
	Qubit       *qubit.Qubit
}

// OuterProduct returns the outer product of the weighted state as a matrix.
func (s WeightedState) OuterProduct() *matrix.Matrix {
	return s.Qubit.OuterProduct(s.Qubit)
}

// Normalize normalizes the probabilities of a set of states.
func Normalize(states []WeightedState) []WeightedState {
	// Scale the weights before summing to avoid overflow.
	var scale float64
	for _, s := range states {
		scale = max(scale, s.Probability)
	}

	out := make([]WeightedState, len(states))
	var sum float64
	for i, s := range states {
		out[i] = WeightedState{
			Probability: s.Probability / scale,
			Qubit:       s.Qubit,
		}

		sum += out[i].Probability
	}

	for i := range out {
		out[i].Probability /= sum
	}

	return out
}
