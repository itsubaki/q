package channel_test

import (
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/gate"
)

func TestComposeFunc_empty(t *testing.T) {
	cases := []struct {
		n    int
		want *matrix.Matrix
	}{
		{
			n:    1,
			want: gate.I(1),
		},
		{
			n:    2,
			want: gate.I(2),
		},
	}

	for _, c := range cases {
		ch := channel.ComposeFunc()(c.n)
		if len(ch.Kraus) != 1 {
			t.Errorf("n=%d, Kraus count=%d, want=1", c.n, len(ch.Kraus))
			continue
		}

		if got := ch.Kraus[0]; !got.Equal(c.want) {
			t.Errorf("n=%d, got=%v, want=%v", c.n, got, c.want)
		}
	}
}

func TestComposeFunc(t *testing.T) {
	cases := []struct {
		channel           []channel.ChannelFunc
		isTracePreserving bool
	}{
		{
			channel: []channel.ChannelFunc{
				channel.Pauli(0.3, 0.3, 0.3, 0),
			},
			isTracePreserving: true,
		},
		{
			channel: []channel.ChannelFunc{
				channel.Depolarizing(0.1, 0),
				channel.AmplitudeDamping(0.7, 0),
				channel.PhaseDamping(0.7, 0),
				channel.BitFlip(0.1, 0),
			},
			isTracePreserving: true,
		},
		{
			channel:           []channel.ChannelFunc{},
			isTracePreserving: true,
		},
	}

	for _, c := range cases {
		ch := channel.ComposeFunc(c.channel...)(1)
		if ch.IsTracePreserving() != c.isTracePreserving {
			t.Errorf("channel=%v", c.channel)
		}
	}
}
