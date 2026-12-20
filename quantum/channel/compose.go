package channel

import (
	"slices"

	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/quantum/gate"
)

// ChannelFunc is a function type that generates a quantum channel for a given number of qubits.
type ChannelFunc func(n int) *Channel

// ComposeFunc returns a new quantum channel function that is the composition of multiple quantum channel functions.
// If no functions are given, the returned function maps n to the n-qubit identity channel.
func ComposeFunc(fn ...ChannelFunc) ChannelFunc {
	fn = slices.Clone(fn)
	return func(n int) *Channel {
		if len(fn) == 0 {
			return New(gate.I(n))
		}

		ch := make([]*Channel, len(fn))
		for i, f := range fn {
			ch[i] = f(n)

			if ops := ch[i].Kraus; len(ops) > 0 {
				n = number.Log2(ops[0].Rows)
			}
		}

		return Compose(ch...)
	}
}

// Compose returns a new quantum channel that is the composition of multiple quantum channels.
// If no channels are given, it returns the single-qubit identity channel.
func Compose(channels ...*Channel) *Channel {
	switch len(channels) {
	case 0:
		return New(gate.I(1))
	case 1:
		ops := slices.Clone(channels[0].Kraus)
		for i, op := range ops {
			ops[i] = op.Clone()
		}

		return New(ops...)
	}

	result := channels[0]
	for _, c := range channels[1:] {
		result = result.Compose(c)
	}

	return result
}
