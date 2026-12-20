package channel_test

import (
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/gate"
)

func TestCompose(t *testing.T) {
	cases := []struct {
		name string
		ch   func() *channel.Channel
		want *matrix.Matrix
	}{
		{
			name: "replacing a composed operator leaves the input unchanged",
			ch: func() *channel.Channel {
				in := channel.New(gate.X())
				out := channel.Compose(in)
				out.Kraus[0] = gate.Z()
				return in
			},
			want: gate.X(),
		},
		{
			name: "editing the original matrix leaves the composition unchanged",
			ch: func() *channel.Channel {
				in := channel.New(gate.X())
				out := channel.Compose(in)
				in.Kraus[0].Set(0, 1, -1)
				return out
			},
			want: gate.X(),
		},
		{
			name: "replacing an input function leaves the composition unchanged",
			ch: func() *channel.Channel {
				fn := []channel.ChannelFunc{
					func(n int) *channel.Channel { return channel.New(gate.X(n)) },
					func(n int) *channel.Channel { return channel.New(gate.H(n)) },
				}

				composed := channel.ComposeFunc(fn...)
				fn[0] = fn[1]
				return composed(1)
			},
			want: matrix.MatMul(gate.H(), gate.X()),
		},
		{
			name: "X followed by H",
			ch: func() *channel.Channel {
				return channel.Compose(channel.New(gate.X()), channel.New(gate.H()))
			},
			want: matrix.MatMul(gate.H(), gate.X()),
		},
		{
			name: "no arguments",
			ch: func() *channel.Channel {
				return channel.Compose()
			},
			want: matrix.Identity(2),
		},
		{
			name: "empty slice",
			ch: func() *channel.Channel {
				return channel.Compose([]*channel.Channel{}...)
			},
			want: matrix.Identity(2),
		},
		{
			name: "empty composition on 0 qubits",
			ch: func() *channel.Channel {
				return channel.ComposeFunc()(0)
			},
			want: matrix.Identity(1),
		},
		{
			name: "empty composition on 1 qubit",
			ch: func() *channel.Channel {
				return channel.ComposeFunc()(1)
			},
			want: gate.I(1),
		},
		{
			name: "empty composition on 2 qubits",
			ch: func() *channel.Channel {
				return channel.ComposeFunc()(2)
			},
			want: gate.I(2),
		},
	}

	for _, c := range cases {
		ch := c.ch()
		if got := len(ch.Kraus); got != 1 {
			t.Errorf("%s: Kraus count=%d, want=1", c.name, got)
			continue
		}

		if got := ch.Kraus[0]; !got.Equal(c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestComposeFunc(t *testing.T) {
	cases := []struct {
		channel []channel.ChannelFunc
		want    bool
	}{
		{
			channel: []channel.ChannelFunc{
				channel.Pauli(0.3, 0.3, 0.3, 0),
			},
			want: true,
		},
		{
			channel: []channel.ChannelFunc{
				channel.Depolarizing(0.1, 0),
				channel.AmplitudeDamping(0.7, 0),
				channel.PhaseDamping(0.7, 0),
				channel.BitFlip(0.1, 0),
			},
			want: true,
		},
		{
			channel: []channel.ChannelFunc{},
			want:    true,
		},
	}

	for _, c := range cases {
		ch := channel.ComposeFunc(c.channel...)(1)
		if got := ch.IsTracePreserving(); got != c.want {
			t.Errorf("ComposeFunc with %d channels: IsTracePreserving() = %v, want %v", len(c.channel), got, c.want)
		}
	}
}

func TestComposeFunc_qubitCount(t *testing.T) {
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
				t.Errorf("ComposeFunc with n=%d passed %d qubits to next channel, want %d", c.n, n, c.want)
			}

			return channel.New(gate.I(n))
		}

		ch := channel.ComposeFunc(c.channel, next)(c.n)
		if !ch.IsTracePreserving() {
			t.Errorf("composed channel does not preserve trace for n=%d", c.n)
		}
	}
}
