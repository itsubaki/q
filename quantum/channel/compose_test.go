package channel_test

import (
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/gate"
)

func TestCompose_empty(t *testing.T) {
	cases := []struct {
		name string
		ch   *channel.Channel
		want *matrix.Matrix
	}{
		{
			name: "no arguments",
			ch:   channel.Compose(),
			want: matrix.Identity(2),
		},
		{
			name: "empty slice",
			ch:   channel.Compose([]*channel.Channel{}...),
			want: matrix.Identity(2),
		},
	}

	for _, c := range cases {
		if got := len(c.ch.Kraus); got != 1 {
			t.Errorf("%s: Kraus count=%d, want=1", c.name, got)
			continue
		}

		if got := c.ch.Kraus[0]; !got.Equal(c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestComposeFunc_empty(t *testing.T) {
	cases := []struct {
		n    int
		want *matrix.Matrix
	}{
		{
			n:    0,
			want: matrix.Identity(1),
		},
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

func TestComposeFunc_change(t *testing.T) {
	cases := []struct {
		channel channel.ChannelFunc
		n       int
		want    int
	}{
		{
			channel: func(n int) *channel.Channel {
				return channel.New(gate.I(n).TensorProduct(matrix.New(
					[]complex128{1},
					[]complex128{0},
				)))
			},
			n:    1,
			want: 2,
		},
		{
			channel: func(n int) *channel.Channel {
				return channel.New(
					gate.I(n-1).TensorProduct(matrix.New([]complex128{1, 0})),
					gate.I(n-1).TensorProduct(matrix.New([]complex128{0, 1})),
				)
			},
			n:    2,
			want: 1,
		},
	}

	for _, c := range cases {
		next := func(n int) *channel.Channel {
			if n != c.want {
				t.Fatalf("n=%d, want=%d", n, c.want)
			}

			return channel.New(gate.I(n))
		}

		ch := channel.ComposeFunc(c.channel, next)(c.n)
		if !ch.IsTracePreserving() {
			t.Errorf("composed channel does not preserve trace for n=%d", c.n)
		}
	}
}
