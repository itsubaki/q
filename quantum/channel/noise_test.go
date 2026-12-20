package channel_test

import (
	"math"
	"testing"

	"github.com/itsubaki/q/quantum/channel"
)

func TestPauli(t *testing.T) {
	cases := []struct {
		px   float64
		py   float64
		pz   float64
		want bool
	}{
		{
			px:   0,
			py:   0,
			pz:   0,
			want: true,
		},
		{
			px:   0.1,
			py:   0.2,
			pz:   0.3,
			want: true,
		},
		{
			px:   0.8,
			py:   0.1,
			pz:   0.1,
			want: true,
		},
		{
			px:   0.5,
			py:   0.4,
			pz:   0.1,
			want: true,
		},
	}

	for _, c := range cases {
		ch := channel.Pauli(c.px, c.py, c.pz, 0)(1)

		if got := ch.IsTracePreserving(); got != c.want {
			t.Errorf("pX=%v pY=%v pZ=%v, got=%v, want=%v", c.px, c.py, c.pz, got, c.want)
		}
	}
}

func FuzzPauli(f *testing.F) {
	f.Add(0.0, 0.0, 0.0)
	f.Add(0.1, 0.2, 0.3)
	f.Add(0.3, 0.3, 0.3)

	f.Fuzz(func(t *testing.T, pX, pY, pZ float64) {
		if math.IsNaN(pX) || math.IsNaN(pY) || math.IsNaN(pZ) {
			return
		}

		if math.IsInf(pX, 0) || math.IsInf(pY, 0) || math.IsInf(pZ, 0) {
			return
		}

		if pX < 0 || pY < 0 || pZ < 0 || pX+pY+pZ > 1 {
			return
		}

		pauli := channel.Pauli(pX, pY, pZ, 0)(1)
		if !pauli.IsTracePreserving() {
			t.Errorf("pX=%v pY=%v pZ=%v", pX, pY, pZ)
		}
	})
}
