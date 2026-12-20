package channel_test

import (
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/gate"
)

func TestChannel_IsTracePreserving(t *testing.T) {
	cases := []struct {
		channel *channel.Channel
		want    bool
	}{
		{
			channel: channel.New(),
			want:    false,
		},
		{
			channel: channel.Pauli(0.3, 0.3, 0.3, 0)(1),
			want:    true,
		},
		{
			channel: channel.Depolarizing(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.PhaseDamping(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.AmplitudeDamping(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.Flip(0.5, gate.Z(), 0)(1),
			want:    true,
		},
		{
			channel: channel.BitFlip(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.PhaseFlip(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.BitPhaseFlip(0.5, 0)(1),
			want:    true,
		},
		{
			channel: channel.New(gate.I().TensorProduct(matrix.New(
				[]complex128{1},
				[]complex128{0},
			))),
			want: true,
		},
		{
			channel: channel.New(
				gate.I().TensorProduct(matrix.New([]complex128{1, 0})),
				gate.I().TensorProduct(matrix.New([]complex128{0, 1})),
			),
			want: true,
		},
		{
			channel: channel.New(gate.I().TensorProduct(matrix.New([]complex128{1, 0}))),
			want:    false,
		},
	}

	for _, c := range cases {
		if got := c.channel.IsTracePreserving(); got != c.want {
			t.Errorf("%v.IsTracePreserving() = %v, want %v", c.channel, got, c.want)
		}
	}
}
