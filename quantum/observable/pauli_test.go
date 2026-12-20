package observable_test

import (
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/observable"
)

func TestPauli(t *testing.T) {
	cases := []struct {
		s string
	}{
		{
			s: "I",
		},
		{
			s: "X",
		},
		{
			s: "Y",
		},
		{
			s: "Z",
		},
		{
			s: "IX",
		},
		{
			s: "IY",
		},
		{
			s: "IZ",
		},
		{
			s: "XIZ",
		},
		{
			s: "YIZ",
		},
		{
			s: "ZIZ",
		},
	}

	for _, c := range cases {
		if !observable.Pauli(c.s).IsHermitian() {
			t.Errorf("observable.Pauli(%s) is not Hermitian", c.s)
		}
	}
}

func TestI(t *testing.T) {
	cases := []struct {
		n    []int
		want *matrix.Matrix
	}{
		{
			n:    []int{},
			want: gate.I(),
		},
		{
			n:    []int{1},
			want: gate.I(1),
		},
		{
			n:    []int{2},
			want: gate.I(2),
		},
	}

	for _, c := range cases {
		got := observable.I(c.n...)
		if !got.Equal(c.want) {
			t.Errorf("observable.I(%v) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestX(t *testing.T) {
	cases := []struct {
		n    []int
		want *matrix.Matrix
	}{
		{
			n:    []int{},
			want: gate.X(),
		},
		{
			n:    []int{1},
			want: gate.X(1),
		},
		{
			n:    []int{2},
			want: gate.X(2),
		},
	}

	for _, c := range cases {
		got := observable.X(c.n...)
		if !got.Equal(c.want) {
			t.Errorf("observable.X(%v) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestY(t *testing.T) {
	cases := []struct {
		n    []int
		want *matrix.Matrix
	}{
		{
			n:    []int{},
			want: gate.Y(),
		},
		{
			n:    []int{1},
			want: gate.Y(1),
		},
		{
			n:    []int{2},
			want: gate.Y(2),
		},
	}

	for _, c := range cases {
		got := observable.Y(c.n...)
		if !got.Equal(c.want) {
			t.Errorf("observable.Y(%v) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestZ(t *testing.T) {
	cases := []struct {
		n    []int
		want *matrix.Matrix
	}{
		{
			n:    []int{},
			want: gate.Z(),
		},
		{
			n:    []int{1},
			want: gate.Z(1),
		},
		{
			n:    []int{2},
			want: gate.Z(2),
		},
	}

	for _, c := range cases {
		got := observable.Z(c.n...)
		if !got.Equal(c.want) {
			t.Errorf("observable.Z(%v) = %v, want %v", c.n, got, c.want)
		}
	}
}
