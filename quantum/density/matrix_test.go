package density_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/density"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/observable"
	"github.com/itsubaki/q/quantum/qubit"
)

func ExampleDensityMatrix_RelativeEntropy() {
	const p = 0.001

	rho := density.New(qubit.Zeros(2))
	sigma, err := density.NewMixed([]density.WeightedState{
		{
			Probability: p,
			Qubit:       qubit.Zeros(2),
		},
		{
			Probability: 1 - p,
			Qubit:       qubit.Pluses(2),
		},
	})
	if err != nil {
		panic(err)
	}

	d, err := rho.RelativeEntropy(sigma)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.10f\n", d)

	// Output:
	// 7.7822584625
}

func ExampleDensityMatrix_RelativeEntropy_nearlySingular() {
	const p = 1e-9

	rho := density.New(qubit.Zeros(2))
	sigma, err := density.NewMixed([]density.WeightedState{
		{
			Probability: p,
			Qubit:       qubit.Zeros(2),
		},
		{
			Probability: 1 - p,
			Qubit:       qubit.Pluses(2),
		},
	})
	if err != nil {
		panic(err)
	}

	d, err := rho.RelativeEntropy(sigma)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.6f\n", d)

	// Output:
	// 22.734293
}

func ExampleDensityMatrix_RelativeEntropy_unitary() {
	const p = 0x1p-52

	rho := density.New(qubit.Zero())
	sigma, err := density.NewMixed([]density.WeightedState{
		{
			Probability: p,
			Qubit:       qubit.Zero(),
		},
		{
			Probability: 1 - p,
			Qubit:       qubit.One(),
		},
	})
	if err != nil {
		panic(err)
	}

	for _, u := range []*matrix.Matrix{gate.I(), gate.H()} {
		r, s := rho.Apply(u), sigma.Apply(u)

		d, err := r.RelativeEntropy(s)
		if err != nil {
			panic(err)
		}

		f, err := r.Fidelity(s)
		if err != nil {
			panic(err)
		}

		fmt.Printf("%.6f %.8g\n", d, f)
	}

	// Output:
	// 52.000000 1.4901161e-08
	// 52.000000 1.4901161e-08
}

func Example_channel() {
	p, post, err := density.New(qubit.One()).
		AmplitudeDamping(0.9).
		BitFlip(0.5).
		Measure(observable.Projector(
			qubit.Zero(),
		))
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.4f\n", p)
	for _, r := range post.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// 0.5000
	// [(1+0i) (0+0i)]
	// [(0+0i) (0+0i)]
}

func Example_composeFunc() {
	composed := channel.ComposeFunc(
		channel.AmplitudeDamping(0.9, 0),
		channel.BitFlip(0.5, 1),
	)

	rho := density.New(qubit.Ones(2)).
		ApplyChannelFunc(composed)

	p, _, err := rho.Measure(observable.Projector(
		qubit.Zeros(2),
	))
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.4f\n", p)

	// Output:
	// 0.4500
}

func Example_nonCommutative() {
	ch1 := channel.AmplitudeDamping(0.9, 0)
	ch2 := channel.BitFlip(0.5, 0)

	rhoA := density.New(qubit.One()).
		ApplyChannelFunc(ch1).
		ApplyChannelFunc(ch2)

	rhoB := density.New(qubit.One()).
		ApplyChannelFunc(ch2).
		ApplyChannelFunc(ch1)

	fmt.Println(rhoA.Equal(rhoB))

	// Output:
	// false
}

func Example_classical() {
	rho, err := density.NewMixed([]density.WeightedState{
		{Probability: 0.5, Qubit: qubit.Zeros(3)},
		{Probability: 0.5, Qubit: qubit.Ones(3)},
	})
	if err != nil {
		panic(err)
	}

	for _, ob := range []*matrix.Matrix{
		observable.Pauli("XXX"),
		observable.Pauli("ZZZ"),
		observable.Pauli("ZZI"),
		observable.Pauli("ZIZ"),
		observable.Pauli("IZZ"),
	} {
		fmt.Println(rho.Expect(ob))
	}

	// Output:
	// 0
	// 0
	// 1
	// 1
	// 1
}

func ExampleDensityMatrix_Expect() {
	rho, err := density.NewMixed([]density.WeightedState{
		{Probability: 0.1, Qubit: qubit.Zero()},
		{Probability: 0.9, Qubit: qubit.Plus()},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("X: %.2v\n", rho.Expect(observable.X()))
	fmt.Printf("Y: %.2v\n", rho.Expect(observable.Y()))
	fmt.Printf("Z: %.2v\n", rho.Expect(observable.Z()))

	// Output:
	// X: 0.9
	// Y: 0
	// Z: 0.1
}

func ExampleDensityMatrix_Measure() {
	rho := density.New(qubit.Zeros(2).Apply(
		matrix.TensorProduct(gate.H(), gate.I()),
		gate.CNOT(2, 0, 1),
	))

	for _, qb := range []*qubit.Qubit{
		qubit.From("00"),
		qubit.From("01"),
		qubit.From("10"),
		qubit.From("11"),
	} {
		p, post, err := rho.Measure(observable.Projector(qb))
		if err != nil {
			panic(err)
		}

		fmt.Printf("%v: %.2f\n", qb.BinaryString(), p)
		for _, r := range post.Seq2() {
			fmt.Println(r)
		}
	}

	// Output:
	// 00: 0.50
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// 01: 0.00
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// 10: 0.00
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// 11: 0.50
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
}

func ExampleDensityMatrix_TensorProduct() {
	s0 := density.New(qubit.Zero())
	s1 := density.New(qubit.One())

	s01 := s0.TensorProduct(s1)
	for _, r := range s01.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleDensityMatrix_TraceOut() {
	rho, err := density.NewMixed([]density.WeightedState{
		{Probability: 0.5, Qubit: qubit.From("00")},
		{Probability: 0.5, Qubit: qubit.From("10")},
	})
	if err != nil {
		panic(err)
	}

	s0 := rho.TraceOut(1)
	s1 := rho.TraceOut(0)

	fmt.Printf("trace: %.2v, purity: %.2v\n", rho.Trace(), rho.Purity())
	fmt.Printf("trace: %.2v, purity: %.2v\n", s0.Trace(), s0.Purity())
	fmt.Printf("trace: %.2v, purity: %.2v\n", s1.Trace(), s1.Purity())

	// Output:
	// trace: 1, purity: 0.5
	// trace: 1, purity: 0.5
	// trace: 1, purity: 1
}

func ExampleDensityMatrix_TraceOut_x8() {
	rho := density.New(qubit.Zeros(3).Apply(
		matrix.TensorProduct(gate.H(), gate.I(), gate.I()),
		gate.CNOT(3, 0, 1),
	))

	s12 := rho.TraceOut(0)
	s02 := rho.TraceOut(1)
	s01 := rho.TraceOut(2)

	fmt.Printf("trace: %.2v, purity: %.2v\n", rho.Trace(), rho.Purity())
	fmt.Printf("trace: %.2v, purity: %.2v\n", s12.Trace(), s12.Purity())
	fmt.Printf("trace: %.2v, purity: %.2v\n", s02.Trace(), s02.Purity())
	fmt.Printf("trace: %.2v, purity: %.2v\n", s01.Trace(), s01.Purity())

	// Output:
	// trace: 1, purity: 1
	// trace: 1, purity: 0.5
	// trace: 1, purity: 0.5
	// trace: 1, purity: 1
}

func ExampleDensityMatrix_Depolarizing() {
	rho := density.New(qubit.Zero())
	s := rho.Depolarizing(0.3)

	for _, qb := range []*qubit.Qubit{
		qubit.Zero(),
		qubit.One(),
	} {
		p, _, err := s.Measure(observable.Projector(qb))
		if err != nil {
			panic(err)
		}

		fmt.Printf("%.2f\n", p)
	}

	// Output:
	// 0.80
	// 0.20
}

func ExampleDensityMatrix_BitFlip() {
	rho := density.New(qubit.Zero())
	s := rho.BitFlip(0.3)

	for _, qb := range []*qubit.Qubit{
		qubit.Zero(),
		qubit.One(),
	} {
		p, _, err := s.Measure(observable.Projector(qb))
		if err != nil {
			panic(err)
		}

		fmt.Printf("%.2f\n", p)
	}

	// Output:
	// 0.70
	// 0.30
}

func ExampleDensityMatrix_BitPhaseFlip() {
	rho := density.New(qubit.Plus())
	s := rho.BitPhaseFlip(0.3)

	for _, qb := range []*qubit.Qubit{
		qubit.Plus(),
		qubit.Minus(),
	} {
		p, _, err := s.Measure(observable.Projector(qb))
		if err != nil {
			panic(err)
		}

		fmt.Printf("%.2f\n", p)
	}

	// Output:
	// 0.70
	// 0.30
}

func ExampleDensityMatrix_PhaseFlip() {
	rho := density.New(qubit.Plus())
	s := rho.PhaseFlip(0.3)

	for _, qb := range []*qubit.Qubit{
		qubit.Plus(),
		qubit.Minus(),
	} {
		p, _, err := s.Measure(observable.Projector(qb))
		if err != nil {
			panic(err)
		}

		fmt.Printf("%.2f\n", p)
	}

	// Output:
	// 0.70
	// 0.30
}

func ExampleDensityMatrix_VonNeumannEntropy() {
	rho := density.New(qubit.Zeros(2).Apply(
		matrix.TensorProduct(gate.H(), gate.I()),
		gate.CNOT(2, 0, 1),
	))

	s0 := rho.TraceOut(1)
	s1 := rho.TraceOut(0)

	h0, err := rho.VonNeumannEntropy()
	if err != nil {
		panic(err)
	}

	h1, err := s0.VonNeumannEntropy()
	if err != nil {
		panic(err)
	}

	h2, err := s1.VonNeumannEntropy()
	if err != nil {
		panic(err)
	}

	fmt.Println(epsilon.IsZeroF64(h0))
	fmt.Println(epsilon.IsOneF64(h1))
	fmt.Println(epsilon.IsOneF64(h2))

	// Output:
	// true
	// true
	// true
}

func ExampleDensityMatrix_Sqrt() {
	rho := density.New(qubit.Zero()).BitFlip(0.25)
	root, err := rho.Sqrt()
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.4f %.4f\n", real(root.At(0, 0)), real(root.At(1, 1)))

	// Output:
	// 0.8660 0.5000
}

func ExampleDensityMatrix_Fidelity() {
	rho := density.New(qubit.Zero())
	sigma := density.New(qubit.Plus())

	fidelity, err := rho.Fidelity(sigma)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.4f\n", fidelity)

	// Output:
	// 0.7071
}

func ExampleDensityMatrix_FidelitySquared() {
	rho := density.New(qubit.Zero())
	sigma := density.New(qubit.Plus())

	fidelity, err := rho.FidelitySquared(sigma)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%.4f\n", fidelity)

	// Output:
	// 0.5000
}

func ExampleDensityMatrix_ApplyKraus() {
	// Append a qubit in the zero state.
	k := gate.I().TensorProduct(matrix.New(
		[]complex128{1},
		[]complex128{0},
	))

	rho := density.New(qubit.One())
	out := rho.ApplyKraus(k)

	fmt.Println(out.Equal(density.New(qubit.From("10"))))

	// Output:
	// true
}

func TestNew_inputIsolation(t *testing.T) {
	qb := qubit.Zero()
	rho := density.New(qb)

	qb.X(0)

	if got := rho.At(0, 0); got != 1 {
		t.Errorf("New after input mutation: At(0, 0) = %v, want 1", got)
	}

	got, err := rho.RelativeEntropy(density.New(qubit.Zero()))
	if err != nil {
		t.Fatal(err)
	}

	if got != 0 {
		t.Errorf("New after input mutation: RelativeEntropy = %v, want 0", got)
	}
}

func TestDensityMatrix_Seq2(t *testing.T) {
	rho := density.New(qubit.Zero())

	for _, row := range rho.Seq2() {
		clear(row)
	}

	if got := rho.At(0, 0); got != 1 {
		t.Errorf("Seq2 after clearing returned rows: At(0, 0) = %v, want 1", got)
	}
}

func TestNewMixed(t *testing.T) {
	cases := []struct {
		s       []density.WeightedState
		want    *matrix.Matrix
		wantErr error
	}{
		{
			s:    []density.WeightedState{},
			want: matrix.New(),
		},
		{
			s: []density.WeightedState{
				{Probability: 1, Qubit: qubit.Zero()},
			},
			want: observable.Projector(qubit.Zero()),
		},
		{
			s: []density.WeightedState{
				{Probability: 0.5, Qubit: qubit.Zero()},
				{Probability: 0.5, Qubit: qubit.One()},
			},
			want: matrix.Identity(2).Mul(0.5),
		},
		{
			s: []density.WeightedState{
				{Probability: 0.5, Qubit: qubit.Zero()},
				{Probability: 0.5, Qubit: qubit.Ones(2)},
			},
			wantErr: density.ErrDimensionMismatch,
		},
		{
			s: []density.WeightedState{
				{Probability: 0.5, Qubit: qubit.Ones(2)},
				{Probability: 0.5, Qubit: qubit.Zero()},
			},
			wantErr: density.ErrDimensionMismatch,
		},
	}

	for i, c := range cases {
		got, err := density.NewMixed(c.s)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("case %d: NewMixed: got %v, want %v", i, err, c.wantErr)
			continue
		}

		if err != nil {
			if got != nil {
				t.Errorf("case %d: NewMixed returned a non-nil matrix on error", i)
			}

			continue
		}

		rows, cols := got.Dim()
		if rows != c.want.Rows || cols != c.want.Cols {
			t.Errorf("case %d: got %dx%d, want %dx%d", i, rows, cols, c.want.Rows, c.want.Cols)
			continue
		}

		for j, row := range got.Seq2() {
			for k, z := range row {
				if !epsilon.IsClose(z, c.want.At(j, k)) {
					t.Errorf("case %d: got[%d,%d]=%v, want %v", i, j, k, z, c.want.At(j, k))
				}
			}
		}
	}
}

func TestDensityMatrix_IsHermitian(t *testing.T) {
	cases := []struct {
		s    []density.WeightedState
		want bool
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			want: true,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.One(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.One(),
				},
			},
			want: true,
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		got := rho.IsHermitian()
		if got != c.want {
			t.Errorf("case %d: IsHermitian got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_Trace(t *testing.T) {
	cases := []struct {
		s    []density.WeightedState
		want float64
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1e308,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 1e308,
					Qubit:       qubit.One(),
				},
			},
			want: 1.0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			want: 1.0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.One(),
				},
			},
			want: 1.0,
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		got := rho.Trace()
		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: Trace got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_Purity(t *testing.T) {
	type want struct {
		Purity  float64
		IsPure  bool
		IsMixed bool
	}

	cases := []struct {
		s    []density.WeightedState
		want want
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			want: want{
				Purity:  1.0,
				IsPure:  true,
				IsMixed: false,
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.One(),
				},
			},
			want: want{
				Purity:  0.82,
				IsPure:  false,
				IsMixed: true,
			},
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		if got := rho.Purity(); !epsilon.IsCloseF64(got, c.want.Purity) {
			t.Errorf("case %d: Purity() = %v, want %v", i, got, c.want.Purity)
		}

		if got := rho.IsPure(); got != c.want.IsPure {
			t.Errorf("case %d: IsPure() = %v, want %v", i, got, c.want.IsPure)
		}

		if got := rho.IsMixed(); got != c.want.IsMixed {
			t.Errorf("case %d: IsMixed() = %v, want %v", i, got, c.want.IsMixed)
		}
	}
}

func TestDensityMatrix_Expect(t *testing.T) {
	type want struct {
		Trace  float64
		Purity float64
		Value  float64
	}

	cases := []struct {
		s    []density.WeightedState
		m    *matrix.Matrix
		want want
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.One(),
				},
			},
			m: gate.X(),
			want: want{
				Trace:  1,
				Purity: 0.82,
				Value:  0.0,
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.9,
					Qubit:       qubit.Plus(),
				},
			},
			m: gate.X(),
			want: want{
				Trace:  1,
				Purity: 0.91,
				Value:  0.9,
			},
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		if got := rho.Trace(); !epsilon.IsCloseF64(got, c.want.Trace) {
			t.Errorf("case %d: Trace() = %v, want %v", i, got, c.want.Trace)
		}

		if got := rho.Purity(); !epsilon.IsCloseF64(got, c.want.Purity) {
			t.Errorf("case %d: Purity() = %v, want %v", i, got, c.want.Purity)
		}

		if got := rho.Expect(c.m); !epsilon.IsCloseF64(got, c.want.Value) {
			t.Errorf("case %d: Expect(%v) = %v, want %v", i, c.m, got, c.want.Value)
		}
	}
}

func TestDensityMatrix_Apply(t *testing.T) {
	cases := []struct {
		s    []density.WeightedState
		u    *matrix.Matrix
		m    *qubit.Qubit
		want float64
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			u:    gate.X(),
			m:    qubit.Zero(),
			want: 0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			u:    gate.X(),
			m:    qubit.One(),
			want: 1,
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		got, _, err := rho.
			Apply(c.u).
			Measure(observable.Projector(c.m))
		if err != nil {
			t.Errorf("case %d: Measure after Apply: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: Apply got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_PartialTrace_rareState(t *testing.T) {
	const p = 1e-28

	// Tracing out an independent auxiliary qubit preserves the rare state.
	rho := density.New(qubit.One()).Apply(gate.H())
	sigma := density.New(qubit.Zero()).
		BitFlip(p).
		Apply(gate.H()).
		Clone().
		TensorProduct(density.New(qubit.Plus())).
		PartialTrace(1)

	d, err := rho.RelativeEntropy(sigma)
	if want := -math.Log2(p); err != nil || !epsilon.IsCloseF64(d, want, 1e-12, 0) {
		t.Errorf("RelativeEntropy: got %v, %v, want %v, nil", d, err, want)
	}

	f, err := rho.Fidelity(sigma)
	if want := math.Sqrt(p); err != nil || !epsilon.IsCloseF64(f, want, 0, 1e-12) {
		t.Errorf("Fidelity: got %v, %v, want %v, nil", f, err, want)
	}

	prob, post, err := sigma.Measure(observable.Projector(qubit.Minus()))
	if err != nil {
		t.Fatal(err)
	}

	if !epsilon.IsCloseF64(prob, p, 0, 1e-12) {
		t.Errorf("Measure: got probability %v, want %v", prob, p)
	}

	if !post.Equal(rho, 1e-12) {
		t.Errorf("Measure: got state %v, want |->", post)
	}
}

func TestDensityMatrix_TraceOut(t *testing.T) {
	type Case struct {
		qb   []int
		want [][]complex128
	}

	cases := []struct {
		s  []density.WeightedState
		cs []Case
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Zeros(2),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{1, 0},
						{0, 0},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{1, 0},
						{0, 0},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Ones(2),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0, 0},
						{0, 1},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0, 0},
						{0, 1},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Zeros(2).Apply(gate.H(2)),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0.5, 0.5},
						{0.5, 0.5},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0.5, 0.5},
						{0.5, 0.5},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.5,
					Qubit:       qubit.Zeros(2),
				},
				{
					Probability: 0.5,
					Qubit:       qubit.Ones(2),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0.5, 0},
						{0, 0.5},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0.5, 0},
						{0, 0.5},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.5,
					Qubit:       qubit.Zeros(2).Apply(gate.H(2)),
				},
				{
					Probability: 0.5,
					Qubit:       qubit.Ones(2),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0.25, 0.25},
						{0.25, 0.75},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0.25, 0.25},
						{0.25, 0.75},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.75,
					Qubit:       qubit.Zeros(2).Apply(gate.H(2)),
				},
				{
					Probability: 0.25,
					Qubit:       qubit.Ones(2).Apply(gate.H(2)),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0.5, 0.25},
						{0.25, 0.5},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0.5, 0.25},
						{0.25, 0.5},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.25,
					Qubit:       qubit.Zeros(2).Apply(gate.H(2)),
				},
				{
					Probability: 0.75,
					Qubit:       qubit.Ones(2).Apply(gate.H(2)),
				},
			},
			cs: []Case{
				{
					qb: []int{0},
					want: [][]complex128{
						{0.5, -0.25},
						{-0.25, 0.5},
					},
				},
				{
					qb: []int{1},
					want: [][]complex128{
						{0.5, -0.25},
						{-0.25, 0.5},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Zeros(3),
				},
			},
			cs: []Case{
				{
					qb: []int{0, 1},
					want: [][]complex128{
						{1, 0},
						{0, 0},
					},
				},
				{
					qb: []int{1, 2},
					want: [][]complex128{
						{1, 0},
						{0, 0},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Ones(3),
				},
			},
			cs: []Case{
				{
					qb: []int{0, 0},
					want: [][]complex128{
						{0, 0, 0, 0},
						{0, 0, 0, 0},
						{0, 0, 0, 0},
						{0, 0, 0, 1},
					},
				},
				{
					qb: []int{1, 0, 1},
					want: [][]complex128{
						{0, 0},
						{0, 1},
					},
				},
				{
					qb:   []int{0, 1, 2},
					want: [][]complex128{{1}},
				},
				{
					qb:   []int{2, 1, 0, 2},
					want: [][]complex128{{1}},
				},
				{
					qb: []int{0, 1},
					want: [][]complex128{
						{0, 0},
						{0, 1},
					},
				},
				{
					qb: []int{1, 2},
					want: [][]complex128{
						{0, 0},
						{0, 1},
					},
				},
			},
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1.0,
					Qubit:       qubit.Zeros(3).Apply(gate.H(3)),
				},
			},
			cs: []Case{
				{
					qb: []int{0, 1},
					want: [][]complex128{
						{0.5, 0.5},
						{0.5, 0.5},
					},
				},
				{
					qb: []int{1, 2},
					want: [][]complex128{
						{0.5, 0.5},
						{0.5, 0.5},
					},
				},
			},
		},
	}

	equal := func(a *density.DensityMatrix, b [][]complex128) bool {
		p, q := a.Dim()
		if p != len(b) || q != len(b[0]) {
			return false
		}

		for i := range b {
			for j := range b[i] {
				if !epsilon.IsClose(a.At(i, j), b[i][j]) {
					return false
				}
			}
		}

		return true
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		for _, s := range c.cs {
			got := rho.TraceOut(s.qb...)
			if !equal(got, s.want) {
				t.Errorf("case %d: TraceOut(%v) = %v, want %v", i, s.qb, got, s.want)
			}

			if trace := got.Trace(); !epsilon.IsCloseF64(trace, 1) {
				t.Errorf("case %d: TraceOut(%v).Trace() = %v, want 1", i, s.qb, trace)
			}

			if purity := got.Purity(); purity > 1 && !epsilon.IsCloseF64(purity, 1) {
				t.Errorf("case %d: TraceOut(%v).Purity() = %v, want <= 1", i, s.qb, purity)
			}
		}
	}
}

func TestDensityMatrix_ApplyChannelFunc(t *testing.T) {
	cases := []struct {
		channelFunc []channel.ChannelFunc
		want        float64
	}{
		{
			channelFunc: []channel.ChannelFunc{},
			want:        1.0,
		},
		{
			channelFunc: []channel.ChannelFunc{
				channel.Depolarizing(0.1, 0),
				channel.AmplitudeDamping(0.7, 0),
				channel.PhaseDamping(0.7, 0),
				channel.BitFlip(0.1, 0),
			},
			want: 0.884,
		},
	}

	for i, c := range cases {
		got, _, err := density.New(qubit.Zero()).
			ApplyChannelFunc(c.channelFunc...).
			Measure(observable.Projector(qubit.Zero()))
		if err != nil {
			t.Errorf("case %d: Measure after ApplyChannelFunc: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: ApplyChannelFunc got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_ApplyChannelFunc_qubitCount(t *testing.T) {
	cases := []struct {
		in      *density.DensityMatrix
		channel []channel.ChannelFunc
		want    *density.DensityMatrix
	}{
		{
			in: density.New(qubit.One()),
			channel: []channel.ChannelFunc{
				func(n int) *channel.Channel {
					return channel.New(gate.I(n).TensorProduct(matrix.New(
						[]complex128{1},
						[]complex128{0},
					)))
				},
				channel.BitFlip(1, 1),
			},
			want: density.New(qubit.Ones(2)),
		},
		{
			in: density.New(qubit.From("01")),
			channel: []channel.ChannelFunc{
				func(n int) *channel.Channel {
					return channel.New(
						gate.I(n-1).TensorProduct(matrix.New([]complex128{1, 0})),
						gate.I(n-1).TensorProduct(matrix.New([]complex128{0, 1})),
					)
				},
				channel.BitFlip(1, 0),
			},
			want: density.New(qubit.One()),
		},
	}

	for i, c := range cases {
		if got := c.in.ApplyChannelFunc(c.channel...); !got.Equal(c.want) {
			t.Errorf("case %d: ApplyChannelFunc = %v, want %v", i, got, c.want)
		}

		composed := channel.ComposeFunc(c.channel...)(c.in.NumQubits())
		if got := c.in.ApplyChannel(composed); !got.Equal(c.want) {
			t.Errorf("case %d: ApplyChannel with composed channel = %v, want %v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_ApplyKraus(t *testing.T) {
	cases := []struct {
		kraus []*matrix.Matrix
		want  float64
	}{
		{
			kraus: []*matrix.Matrix{},
			want:  1.0,
		},
		{
			kraus: channel.Depolarizing(0.1, 0)(1).Kraus,
			want:  0.9333333333333332,
		},
	}

	for i, c := range cases {
		got, _, err := density.New(qubit.Zero()).
			ApplyKraus(c.kraus...).
			Measure(observable.Projector(qubit.Zero()))
		if err != nil {
			t.Errorf("case %d: Measure after ApplyKraus: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: ApplyKraus got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_Flip(t *testing.T) {
	cases := []struct {
		s  *qubit.Qubit
		g  *matrix.Matrix
		p  float64
		qb int
		m  []struct {
			q *qubit.Qubit
			p float64
		}
	}{
		{
			s:  qubit.From("00"),
			g:  gate.X(),
			p:  0.3,
			qb: 0,
			m: []struct {
				q *qubit.Qubit
				p float64
			}{
				{
					q: qubit.From("00"),
					p: 0.7,
				},
				{
					q: qubit.From("10"),
					p: 0.3,
				},
			},
		},
		{
			s:  qubit.From("00"),
			g:  gate.X(),
			p:  0.3,
			qb: 1,
			m: []struct {
				q *qubit.Qubit
				p float64
			}{
				{
					q: qubit.From("00"),
					p: 0.7,
				},
				{
					q: qubit.From("01"),
					p: 0.3,
				},
			},
		},
	}

	for i, c := range cases {
		s := density.New(c.s).Flip(c.p, c.g, c.qb)

		for _, m := range c.m {
			p, _, err := s.Measure(observable.Projector(m.q))
			if err != nil {
				t.Errorf("case %d: Measure after Flip: %v", i, err)
				continue
			}

			if !epsilon.IsCloseF64(p, m.p) {
				t.Errorf("case %d: Flip got=%v, want=%v", i, p, m.p)
			}
		}
	}
}

func TestDensityMatrix_AmplitudeDamping(t *testing.T) {
	cases := []struct {
		q     *qubit.Qubit
		gamma float64
		qb    int
		m     *qubit.Qubit
		p     float64
	}{
		{
			q:     qubit.Plus(),
			gamma: 0.3,
			qb:    0,
			m:     qubit.Zero(),
			p:     0.65,
		},
		{
			q:     qubit.Plus(),
			gamma: 0.6,
			qb:    0,
			m:     qubit.Zero(),
			p:     0.8,
		},
		{
			q:     qubit.Plus(),
			gamma: 0.9,
			qb:    0,
			m:     qubit.Zero(),
			p:     0.95,
		},
		{
			q:     qubit.Plus(),
			gamma: 1.0,
			qb:    0,
			m:     qubit.Zero(),
			p:     1.0,
		},
	}

	for i, c := range cases {
		p, _, err := density.New(c.q).
			AmplitudeDamping(c.gamma, c.qb).
			Measure(observable.Projector(c.m))
		if err != nil {
			t.Errorf("case %d: Measure after AmplitudeDamping: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(p, c.p) {
			t.Errorf("case %d: AmplitudeDamping got=%v, want=%v", i, p, c.p)
		}
	}
}

func TestDensityMatrix_PhaseDamping(t *testing.T) {
	cases := []struct {
		qubit *qubit.Qubit
		g     float64
		m     *qubit.Qubit
		want  float64
	}{
		{
			qubit: qubit.Zero(),
			g:     0.3,
			m:     qubit.Zero(),
			want:  1.0,
		},
		{
			qubit: qubit.One(),
			g:     0.3,
			m:     qubit.One(),
			want:  1.0,
		},
		{
			qubit: qubit.Plus(),
			g:     0.3,
			m:     qubit.Zero(),
			want:  0.5,
		},
		{
			qubit: qubit.Plus(),
			g:     0.3,
			m:     qubit.One(),
			want:  0.5,
		},
		{
			qubit: qubit.Plus(),
			g:     0.3,
			m:     qubit.Plus(),
			want:  0.5 + 0.5*math.Sqrt(1-0.3),
		},
		{
			qubit: qubit.Plus(),
			g:     0.3,
			m:     qubit.Minus(),
			want:  0.5 - 0.5*math.Sqrt(1-0.3),
		},
		{
			qubit: qubit.Plus(),
			g:     0.0,
			m:     qubit.Plus(),
			want:  1.0,
		},
		{
			qubit: qubit.Plus(),
			g:     1.0,
			m:     qubit.Plus(),
			want:  0.5,
		},
	}

	for i, c := range cases {
		got, _, err := density.New(c.qubit).
			PhaseDamping(c.g, 0).
			Measure(observable.Projector(c.m))
		if err != nil {
			t.Errorf("case %d: Measure after PhaseDamping: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: PhaseDamping got %v, want %v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_Pauli(t *testing.T) {
	cases := []struct {
		qubit *qubit.Qubit
		pX    float64
		pY    float64
		pZ    float64
		m     *qubit.Qubit
		want  float64
	}{
		{
			qubit: qubit.Zero(),
			pX:    0,
			pY:    0,
			pZ:    0,
			m:     qubit.Zero(),
			want:  1.0,
		},
		{
			qubit: qubit.Zero(),
			pX:    1.0,
			pY:    0,
			pZ:    0,
			m:     qubit.One(),
			want:  1.0,
		},
		{
			qubit: qubit.Zero(),
			pX:    0.5,
			pY:    0,
			pZ:    0,
			m:     qubit.Zero(),
			want:  0.5,
		},
		{
			qubit: qubit.Zero(),
			pX:    0.5,
			pY:    0,
			pZ:    0,
			m:     qubit.One(),
			want:  0.5,
		},
		{
			qubit: qubit.Zero(),
			pX:    0,
			pY:    0,
			pZ:    1.0,
			m:     qubit.Zero(),
			want:  1.0,
		},
		{
			qubit: qubit.Plus(),
			pX:    0,
			pY:    0,
			pZ:    1.0,
			m:     qubit.Minus(),
			want:  1.0,
		},
		{
			qubit: qubit.Zero(),
			pX:    0,
			pY:    1.0,
			pZ:    0,
			m:     qubit.One(),
			want:  1.0,
		},
		{
			qubit: qubit.Zero(),
			pX:    1.0 / 3,
			pY:    1.0 / 3,
			pZ:    1.0 / 3,
			m:     qubit.Zero(),
			want:  1.0 / 3,
		},
		{
			qubit: qubit.Zero(),
			pX:    1.0 / 3,
			pY:    1.0 / 3,
			pZ:    1.0 / 3,
			m:     qubit.One(),
			want:  1.0/3 + 1.0/3,
		},
	}

	for i, c := range cases {
		got, _, err := density.New(c.qubit).
			Pauli(c.pX, c.pY, c.pZ, 0).
			Measure(observable.Projector(c.m))
		if err != nil {
			t.Errorf("case %d: Measure after Pauli: %v", i, err)
			continue
		}

		if !epsilon.IsCloseF64(got, c.want) {
			t.Errorf("case %d: Pauli got %v, want %v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_TraceDistance(t *testing.T) {
	cases := []struct {
		rho     *density.DensityMatrix
		sigma   *density.DensityMatrix
		want    float64
		wantErr error
	}{
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero()),
			want:  0,
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.One()),
			want:  1,
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Plus()),
			want:  math.Sqrt(0.5),
		},
		{
			rho:   density.New(qubit.Zero()).BitFlip(0.5),
			sigma: density.New(qubit.Zero()),
			want:  0.5,
		},
		{
			rho:   density.New(qubit.Plus()),
			sigma: density.New(qubit.Zero()).BitFlip(0.5),
			want:  0.5,
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero().RY(1e-4, 0)),
			want:  math.Sin(5e-5),
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero().RX(1e-4, 0)),
			want:  math.Sin(5e-5),
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero().RY(2e-10, 0)),
			want:  math.Sin(1e-10),
		},
		{
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero()).BitFlip(1e-10),
			want:  1e-10,
		},
		{
			rho: density.New(qubit.Zeros(2)).BitFlip(0.5, 1),
			sigma: density.New(qubit.Zeros(2)).
				BitFlip(0.5, 1).
				BitFlip(1.6e-8, 0),
			want: 1.6e-8,
		},
		{
			rho: density.New(qubit.From("+0")).BitFlip(0.5, 1),
			sigma: density.New(qubit.From("+0")).
				BitFlip(0.5, 1).
				PhaseFlip(1.6e-8, 0),
			want: 1.6e-8,
		},
		{
			rho:     density.New(qubit.Zeros(1)),
			sigma:   density.New(qubit.Zeros(2)),
			wantErr: density.ErrDimensionMismatch,
		},
	}

	for i, c := range cases {
		d0, err := c.rho.TraceDistance(c.rho)
		if err != nil {
			t.Errorf("case %d: TraceDistance(rho, rho): %v", i, err)
			continue
		}

		if !epsilon.IsZeroF64(d0) {
			t.Errorf("case %d: TraceDistance(rho, rho)=%v, want=0", i, d0)
		}

		d1, err := c.sigma.TraceDistance(c.sigma)
		if err != nil {
			t.Errorf("case %d: TraceDistance(sigma, sigma): %v", i, err)
			continue
		}

		if !epsilon.IsZeroF64(d1) {
			t.Errorf("case %d: TraceDistance(sigma, sigma)=%v, want=0", i, d1)
		}

		dAB, err := c.rho.TraceDistance(c.sigma)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("case %d: TraceDistance(rho, sigma): got %v, want %v", i, err, c.wantErr)
		}

		dBA, err := c.sigma.TraceDistance(c.rho)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("case %d: TraceDistance(sigma, rho): got %v, want %v", i, err, c.wantErr)
		}

		if c.wantErr != nil {
			continue
		}

		if !epsilon.IsCloseF64(dAB, c.want, 1e-15, 1e-12) {
			t.Errorf("case %d: TraceDistance(rho, sigma)=%v, want=%v", i, dAB, c.want)
		}

		if !epsilon.IsCloseF64(dBA, c.want, 1e-15, 1e-12) {
			t.Errorf("case %d: TraceDistance(sigma, rho)=%v, want=%v", i, dBA, c.want)
		}

		if !epsilon.IsCloseF64(dAB, dBA, 1e-15, 1e-12) {
			t.Errorf("case %d: gotAB=%v, gotBA=%v", i, dAB, dBA)
		}
	}
}

func TestDensityMatrix_Sqrt(t *testing.T) {
	cases := []struct {
		rho  *density.DensityMatrix
		tol  []float64
		want complex128
	}{
		{
			rho:  density.New(qubit.One()),
			want: 1,
		},
		{
			rho:  density.New(qubit.Zero()).BitFlip(0.25),
			want: 0.5,
		},
		{
			rho:  density.New(qubit.Zero()).BitFlip(2.5e-9),
			want: 5e-5,
		},
		{
			rho:  density.New(qubit.Zero()).BitFlip(4e-6),
			tol:  []float64{1e-4, 1e-5},
			want: 2e-3,
		},
	}

	for i, c := range cases {
		root, err := c.rho.Sqrt(c.tol...)
		if err != nil {
			t.Errorf("case %d: Sqrt: %v", i, err)
			continue
		}

		if got := root.At(1, 1); !epsilon.IsClose(got, c.want, 1e-12) {
			t.Errorf("case %d: Sqrt got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_Fidelity(t *testing.T) {
	type want struct {
		Fidelity float64
		Squared  float64
	}

	cases := []struct {
		name    string
		rho     *density.DensityMatrix
		sigma   *density.DensityMatrix
		want    want
		wantErr error
	}{
		{
			name:  "identical basis states",
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero()),
			want: want{
				Fidelity: 1,
				Squared:  1,
			},
		},
		{
			name:  "orthogonal basis states",
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.One()),
			want: want{
				Fidelity: 0,
				Squared:  0,
			},
		},
		{
			name:  "zero and plus",
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Plus()),
			want: want{
				Fidelity: math.Sqrt(0.5),
				Squared:  0.5,
			},
		},
		{
			name:  "maximally mixed and zero",
			rho:   density.New(qubit.Zero()).BitFlip(0.5),
			sigma: density.New(qubit.Zero()),
			want: want{
				Fidelity: math.Sqrt(0.5),
				Squared:  0.5,
			},
		},
		{
			name:  "plus and maximally mixed",
			rho:   density.New(qubit.Plus()),
			sigma: density.New(qubit.Zero()).BitFlip(0.5),
			want: want{
				Fidelity: math.Sqrt(0.5),
				Squared:  0.5,
			},
		},
		{
			name:  "identical bit flip mixtures",
			rho:   density.New(qubit.Zero()).BitFlip(5e-5),
			sigma: density.New(qubit.Zero()).BitFlip(5e-5),
			want: want{
				Fidelity: 1,
				Squared:  1,
			},
		},
		{
			name:  "identical phase flip mixtures",
			rho:   density.New(qubit.Plus()).PhaseFlip(5e-5),
			sigma: density.New(qubit.Plus()).PhaseFlip(5e-5),
			want: want{
				Fidelity: 1,
				Squared:  1,
			},
		},
		{
			name:  "small bit flip probability",
			rho:   density.New(qubit.Zero()).BitFlip(2.5e-9),
			sigma: density.New(qubit.One()),
			want: want{
				Fidelity: 5e-5,
				Squared:  2.5e-9,
			},
		},
		{
			name:  "identical Bloch states",
			rho:   density.New(qubit.Bloch(1.2, 0.7)),
			sigma: density.New(qubit.Bloch(1.2, 0.7)),
			want: want{
				Fidelity: 1,
				Squared:  1,
			},
		},
		{
			name:  "nearly orthogonal states with overlap near 1e-8",
			rho:   density.New(qubit.Zero().RY(0.23, 0)),
			sigma: density.New(qubit.One().RY(0.23000002020000002, 0)),
			want: want{
				Fidelity: math.Sin(1.01e-8),
				Squared:  math.Pow(math.Sin(1.01e-8), 2),
			},
		},
		{
			name:  "small overlap near 1e-9",
			rho:   density.New(qubit.Zero().RY(0.3, 0)),
			sigma: density.New(qubit.One().RY(0.300000003, 0)),
			want: want{
				Fidelity: math.Sin(1.5e-9),
				Squared:  math.Pow(math.Sin(1.5e-9), 2),
			},
		},
		{
			name: "small off-diagonal block contributes to fidelity",
			rho:  density.New(qubit.Zeros(2).H(0).CX(0, 1).X(1)),
			sigma: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 1 - 0x1p-53, Qubit: qubit.Zeros(2)},
					{Probability: 0x1p-53, Qubit: qubit.Zeros(2).H(0).CX(0, 1).X(1)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			want: want{
				Fidelity: math.Sqrt(0x1p-53),
				Squared:  0x1p-53,
			},
		},
		{
			name:  "noncommuting mixed states with imaginary off-diagonal entries",
			rho:   density.New(qubit.Zero()).BitFlip(0.1),
			sigma: density.New(qubit.Plus().S(0)).PhaseFlip(0.2),
			want: want{
				Fidelity: math.Sqrt(0.74),
				Squared:  0.74,
			},
		},
		{
			name:    "dimension mismatch (1 vs 2 qubits)",
			rho:     density.New(qubit.Zeros(1)),
			sigma:   density.New(qubit.Zeros(2)),
			wantErr: density.ErrDimensionMismatch,
		},
		{
			name:    "dimension mismatch (2 vs 1 qubits)",
			rho:     density.New(qubit.Zeros(2)),
			sigma:   density.New(qubit.Zeros(1)),
			wantErr: density.ErrDimensionMismatch,
		},
	}

	for _, c := range cases {
		f0, err := c.rho.Fidelity(c.rho)
		if err != nil {
			t.Errorf("%s: Fidelity(rho, rho): %v", c.name, err)
			continue
		}

		if !epsilon.IsOneF64(f0) {
			t.Errorf("%s: Fidelity(rho, rho)=%v, want=1", c.name, f0)
		}

		f1, err := c.sigma.Fidelity(c.sigma)
		if err != nil {
			t.Errorf("%s: Fidelity(sigma, sigma): %v", c.name, err)
			continue
		}

		if !epsilon.IsOneF64(f1) {
			t.Errorf("%s: Fidelity(sigma, sigma)=%v, want=1", c.name, f1)
		}

		f2, err := c.rho.Fidelity(c.sigma)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: Fidelity(rho, sigma): got %v, want %v", c.name, err, c.wantErr)
		}

		f3, err := c.sigma.Fidelity(c.rho)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: Fidelity(sigma, rho): got %v, want %v", c.name, err, c.wantErr)
		}

		f4, err := c.rho.FidelitySquared(c.sigma)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: FidelitySquared(rho, sigma): got %v, want %v", c.name, err, c.wantErr)
		}

		if c.wantErr != nil {
			continue
		}

		if !epsilon.IsCloseF64(f2, c.want.Fidelity, 1e-15, 1e-12) {
			t.Errorf("%s: F(rho, sigma)=%v, want=%v", c.name, f2, c.want.Fidelity)
		}

		if !epsilon.IsCloseF64(f3, c.want.Fidelity, 1e-15, 1e-12) {
			t.Errorf("%s: F(sigma, rho)=%v, want=%v", c.name, f3, c.want.Fidelity)
		}

		if !epsilon.IsCloseF64(f4, c.want.Squared, 1e-22, 1e-12) {
			t.Errorf("%s: F²(rho, sigma)=%v, want=%v", c.name, f4, c.want.Squared)
		}
	}
}

func TestDensityMatrix_VonNeumannEntropy(t *testing.T) {
	cases := []struct {
		s    []density.WeightedState
		want float64
	}{
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero().RY(0.15, 0),
				},
			},
			want: 0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
			},
			want: 0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0,
					Qubit:       qubit.One(),
				},
			},
			want: 0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.5,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.5,
					Qubit:       qubit.One(),
				},
			},
			want: 1,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.9,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.1,
					Qubit:       qubit.One(),
				},
			},
			want: -(0.9*math.Log2(0.9) + 0.1*math.Log2(0.1)),
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.5,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.5,
					Qubit:       qubit.Zero(),
				},
			},
			want: 0,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.5,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 0.5,
					Qubit:       qubit.Plus(),
				},
			},
			want: -((0.5+1/(2*math.Sqrt2))*math.Log2(0.5+1/(2*math.Sqrt2)) + (0.5-1/(2*math.Sqrt2))*math.Log2(0.5-1/(2*math.Sqrt2))),
		},
		{
			s: []density.WeightedState{
				{
					Probability: 0.25,
					Qubit:       qubit.From("00"),
				},
				{
					Probability: 0.25,
					Qubit:       qubit.From("01"),
				},
				{
					Probability: 0.25,
					Qubit:       qubit.From("10"),
				},
				{
					Probability: 0.25,
					Qubit:       qubit.From("11"),
				},
			},
			want: 2,
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1 - 1e-9,
					Qubit:       qubit.Zero(),
				},
				{
					Probability: 1e-9,
					Qubit:       qubit.One(),
				},
			},
			want: -((1-1e-9)*math.Log2(1-1e-9) + 1e-9*math.Log2(1e-9)),
		},
		{
			s: []density.WeightedState{
				{
					Probability: 1 - 0x1.4p-52,
					Qubit:       qubit.Zeros(2),
				},
				{
					Probability: 0x1.4p-52,
					Qubit:       qubit.Zeros(2).H(0).CX(0, 1).X(1),
				},
			},
			want: -((1-0x1.4p-52)*math.Log2(1-0x1.4p-52) + 0x1.4p-52*math.Log2(0x1.4p-52)),
		},
	}

	for i, c := range cases {
		rho, err := density.NewMixed(c.s)
		if err != nil {
			t.Errorf("case %d: NewMixed: %v", i, err)
			continue
		}

		got, err := rho.VonNeumannEntropy()
		if err != nil {
			t.Errorf("case %d: VonNeumannEntropy: %v", i, err)
			continue
		}

		if got < 0 || !epsilon.IsCloseF64(got, c.want, epsilon.MachineEpsilon, 1e-12) {
			t.Errorf("case %d: VonNeumannEntropy got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestDensityMatrix_RelativeEntropy(t *testing.T) {
	cases := []struct {
		name    string
		rho     *density.DensityMatrix
		sigma   *density.DensityMatrix
		want    float64
		wantErr error
	}{
		{
			name: "duplicate plus states with zero weight on minus",
			rho:  density.New(qubit.Minus()),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{
						Probability: 0.5,
						Qubit:       qubit.Plus(),
					},
					{
						Probability: 0,
						Qubit:       qubit.Minus(),
					},
					{
						Probability: 0.5,
						Qubit:       qubit.Plus(),
					},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: math.Inf(1),
		},
		{
			name: "duplicate plus states with rare minus component",
			rho:  density.New(qubit.Minus()),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{
						Probability: 0.5,
						Qubit:       qubit.Plus(),
					},
					{
						Probability: 1e-28,
						Qubit:       qubit.Minus(),
					},
					{
						Probability: 0.5,
						Qubit:       qubit.Plus(),
					},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: -math.Log2(1e-28),
		},
		{
			name:  "identical pure states",
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.Zero()),
			want:  0,
		},
		{
			name: "identical diagonal mixtures",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.3, Qubit: qubit.Zero()},
					{Probability: 0.7, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.3, Qubit: qubit.Zero()},
					{Probability: 0.7, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: 0,
		},
		{
			name: "zero and maximally mixed",
			rho:  density.New(qubit.Zero()),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zero()},
					{Probability: 0.5, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: 1,
		},
		{
			name: "plus and maximally mixed",
			rho:  density.New(qubit.Plus()),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zero()},
					{Probability: 0.5, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: 1,
		},
		{
			name: "uniform and biased mixtures",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zero()},
					{Probability: 0.5, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.75, Qubit: qubit.Zero()},
					{Probability: 0.25, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: 0.5*math.Log2(0.5/0.75) + 0.5*math.Log2(0.5/0.25),
		},
		{
			name: "biased and uniform mixtures",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.75, Qubit: qubit.Zero()},
					{Probability: 0.25, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zero()},
					{Probability: 0.5, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: 0.75*math.Log2(0.75/0.5) + 0.25*math.Log2(0.25/0.5),
		},
		{
			name:  "orthogonal pure states",
			rho:   density.New(qubit.Zero()),
			sigma: density.New(qubit.One()),
			want:  math.Inf(1),
		},
		{
			name: "mixed and pure states",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zero()},
					{Probability: 0.5, Qubit: qubit.One()},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			sigma: density.New(qubit.Zero()),
			want:  math.Inf(1),
		},
		{
			name:  "distinct nonorthogonal pure states",
			rho:   density.New(qubit.Plus()),
			sigma: density.New(qubit.Zero()),
			want:  math.Inf(1),
		},
		{
			name:  "identical mixed states",
			rho:   density.New(qubit.Zero()).BitFlip(1e-9),
			sigma: density.New(qubit.Zero()).BitFlip(1e-9),
			want:  0,
		},
		{
			name:  "small positive eigenvalue",
			rho:   density.New(qubit.One()),
			sigma: density.New(qubit.Zero()).BitFlip(1e-9),
			want:  -math.Log2(1e-9),
		},
		{
			name: "positive eigenvalue of a small off-diagonal block",
			rho:  density.New(qubit.Zeros(2).H(0).CX(0, 1).X(1)),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 1 - 0x1p-53, Qubit: qubit.Zeros(2)},
					{Probability: 0x1p-53, Qubit: qubit.Zeros(2).H(0).CX(0, 1).X(1)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: -math.Log2(0x1p-53),
		},
		{
			name: "null eigenvector of a small off-diagonal block",
			rho:  density.New(qubit.Zeros(2).H(0).CX(0, 1).X(1).Z(0)),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 1 - 0x1p-53, Qubit: qubit.Zeros(2)},
					{Probability: 0x1p-53, Qubit: qubit.Zeros(2).H(0).CX(0, 1).X(1)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: math.Inf(1),
		},
		{
			name:  "small weight outside support",
			rho:   density.New(qubit.Zero()).BitFlip(1e-9),
			sigma: density.New(qubit.Zero()),
			want:  math.Inf(1),
		},
		{
			name:  "identical rotated pure states",
			rho:   density.New(qubit.Zero().RY(0.01, 0)),
			sigma: density.New(qubit.Zero().RY(0.01, 0)),
			want:  0,
		},
		{
			name:  "identical pure states with roundoff",
			rho:   density.New(qubit.Zero().RY(0.05, 0)),
			sigma: density.New(qubit.Zero().RY(0.05, 0)),
			want:  0,
		},
		{
			name:  "small eigenvalue contributes to relative entropy",
			rho:   density.New(qubit.Zero()).BitFlip(1e-9),
			sigma: density.New(qubit.Zero()).BitFlip(0.5),
			want:  1 + (1-1e-9)*math.Log2(1-1e-9) + 1e-9*math.Log2(1e-9),
		},
		{
			name: "equal mixture of nonorthogonal states",
			rho:  density.New(qubit.Zeros(2)),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.5, Qubit: qubit.Zeros(2)},
					{Probability: 0.5, Qubit: qubit.Pluses(2)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			want: -0.75*math.Log2(0.75) - 0.25*math.Log2(0.25),
		},
		{
			name: "unequal mixture of nonorthogonal states",
			rho:  density.New(qubit.Zeros(2)),
			sigma: func() *density.DensityMatrix {
				sigma, err := density.NewMixed([]density.WeightedState{
					{Probability: 0.02, Qubit: qubit.Zeros(2)},
					{Probability: 0.98, Qubit: qubit.Pluses(2)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return sigma
			}(),
			// Diagonalize the restriction to |00> and (|01> + |10> + |11>)/sqrt(3).
			want: 4.508214007356919,
		},
		{
			name:  "weight below the support threshold",
			rho:   density.New(qubit.Zero()).BitFlip(1e-28),
			sigma: density.New(qubit.Zero()),
			want:  0,
		},
		{
			name:  "weight at the two-qubit support threshold",
			rho:   density.New(qubit.Zeros(2)).BitFlip(4*epsilon.MachineEpsilon, 0),
			sigma: density.New(qubit.Zeros(2)),
			want:  0,
		},
		{
			name:  "weight above the support threshold",
			rho:   density.New(qubit.Zero()).BitFlip(3 * epsilon.MachineEpsilon),
			sigma: density.New(qubit.Zero()),
			want:  math.Inf(1),
		},
		{
			name:  "same weight below the two-qubit support threshold",
			rho:   density.New(qubit.Zeros(2)).BitFlip(3*epsilon.MachineEpsilon, 0),
			sigma: density.New(qubit.Zeros(2)),
			want:  0,
		},
		{
			name:    "dimension mismatch (1 vs 2 qubits)",
			rho:     density.New(qubit.Zeros(1)),
			sigma:   density.New(qubit.Zeros(2)),
			wantErr: density.ErrDimensionMismatch,
		},
		{
			name:    "dimension mismatch (2 vs 1 qubits)",
			rho:     density.New(qubit.Zeros(2)),
			sigma:   density.New(qubit.Zeros(1)),
			wantErr: density.ErrDimensionMismatch,
		},
	}

	for _, c := range cases {
		got, err := c.rho.RelativeEntropy(c.sigma)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: RelativeEntropy: got %v, want %v", c.name, err, c.wantErr)
			continue
		}

		if err != nil {
			continue
		}

		if got < 0 || !epsilon.IsCloseF64(got, c.want, 1e-12) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestDensityMatrix_RelativeEntropy_nearlySingular(t *testing.T) {
	cases := []struct {
		name string
		op   *matrix.Matrix
	}{
		{
			name: "identity",
			op:   gate.I(2),
		},
		{
			name: "Hadamard",
			op:   gate.H(2),
		},
		{
			name: "complex rotation",
			op:   gate.U(0.7, 0.2, -0.9).TensorProduct(gate.U(0.3, -0.8, 0.6)),
		},
	}

	for _, c := range cases {
		for _, p := range []float64{0, 0.5, 0.001, 1e-9, 1e-12, 1e-16, 1e-28, 1e-100} {
			t.Run(fmt.Sprintf("%s/p=%g", c.name, p), func(t *testing.T) {
				sigma, err := density.NewMixed([]density.WeightedState{
					{
						Probability: p,
						Qubit:       qubit.Zeros(2),
					},
					{
						Probability: 1 - p,
						Qubit:       qubit.Pluses(2),
					},
				})
				if err != nil {
					t.Fatal(err)
				}

				rotated := sigma.Apply(c.op)
				rho := density.New(qubit.Zeros(2)).Apply(c.op)
				outside := density.New(qubit.From("01")).Apply(c.op)

				// In the two-dimensional support the trace is 1 and the determinant
				// is 3p(1-p)/4. Compute the small eigenvalue without subtraction.
				det := 0.75 * p * (1 - p)
				gap := math.Sqrt(1 - 4*det)
				lo := 2 * det / (1 + gap)
				w := (0.75*(1-p) - lo) / gap
				want := -w*math.Log2(lo) - (1-w)*math.Log1p(-lo)/math.Ln2

				got, err := rho.RelativeEntropy(rotated)
				if err != nil || !epsilon.IsCloseF64(got, want, 1e-12, 0) {
					t.Errorf("RelativeEntropy(|00>): got %v, %v, want %v, nil", got, err, want)
				}

				got, err = outside.RelativeEntropy(rotated)
				if err != nil || !math.IsInf(got, 1) {
					t.Errorf("RelativeEntropy(|01>): got %v, %v, want +Inf, nil", got, err)
				}
			})
		}
	}
}

func TestDensityMatrix_RelativeEntropy_rotatedEigenstate(t *testing.T) {
	cases := []struct {
		name string
		op   *matrix.Matrix
	}{
		{
			name: "identity",
			op:   gate.I(),
		},
		{
			name: "Hadamard",
			op:   gate.H(),
		},
		{
			name: "complex rotation",
			op:   gate.U(0.32, -0.7, 0.9),
		},
	}

	for _, c := range cases {
		for _, p := range []float64{0, 1e-9, 0x1p-53, 1e-28, 1e-100, math.SmallestNonzeroFloat64} {
			t.Run(fmt.Sprintf("%s/p=%g", c.name, p), func(t *testing.T) {
				sigma, err := density.NewMixed([]density.WeightedState{
					{
						Probability: 1 - p,
						Qubit:       qubit.Zero(),
					},
					{
						Probability: p,
						Qubit:       qubit.One(),
					},
				})
				if err != nil {
					t.Fatal(err)
				}

				rho := density.New(qubit.One()).Apply(c.op)
				rotated := sigma.Apply(c.op)
				want := -math.Log2(p)

				got, err := rho.RelativeEntropy(rotated)
				if err != nil || !epsilon.IsCloseF64(got, want, 1e-11, 0) {
					t.Errorf("RelativeEntropy(sigma): got %v, %v, want %v, nil", got, err, want)
				}

				root, err := rotated.Sqrt()
				if err != nil {
					t.Fatal(err)
				}

				got, err = rho.RelativeEntropy(root)
				if err != nil || !epsilon.IsCloseF64(got, want/2, 1e-11, 0) {
					t.Errorf("RelativeEntropy(sqrt(sigma)): got %v, %v, want %v, nil", got, err, want/2)
				}
			})
		}
	}
}

func TestDensityMatrix_Measure(t *testing.T) {
	type want struct {
		Probability float64
		Trace       float64
		State       *density.DensityMatrix
	}

	cases := []struct {
		name       string
		rho        *density.DensityMatrix
		projector  *matrix.Matrix
		atol, rtol float64
		want       want
		wantErr    error
	}{
		{
			name:      "roundoff at unit probability",
			rho:       density.New(qubit.Zero().RY(0.1, 0)),
			projector: observable.Projector(qubit.Zero().RY(0.1, 0)),
			rtol:      1e-12,
			want: want{
				Probability: 1,
				Trace:       1,
				State:       density.New(qubit.Zero().RY(0.1, 0)),
			},
		},
		{
			name:      "exactly orthogonal basis states",
			rho:       density.New(qubit.Zero()),
			projector: observable.Projector(qubit.One()),
			rtol:      1e-12,
			want: want{
				Probability: 0,
				Trace:       0,
				State:       density.New(qubit.Zero()).ApplyKraus(matrix.Zero(2, 2)),
			},
		},
		{
			name:      "positive probability below machine epsilon after cancellation",
			rho:       density.New(qubit.Plus()),
			projector: observable.Projector(qubit.Minus().RY(1e-8, 0)),
			atol:      1e-7,
			rtol:      1e-7,
			want: want{
				Probability: math.Pow(math.Sin(5e-9), 2),
				Trace:       1,
				State:       density.New(qubit.Minus().RY(1e-8, 0)),
			},
		},
		{
			name:      "projector with imaginary off-diagonal entries",
			rho:       density.New(qubit.Plus().S(0)),
			projector: observable.Projector(qubit.Plus().S(0)),
			rtol:      1e-12,
			want: want{
				Probability: 1,
				Trace:       1,
				State:       density.New(qubit.Plus().S(0)),
			},
		},
		{
			name:      "subnormal probability",
			rho:       density.New(qubit.Zero()).BitFlip(1e-310),
			projector: observable.Projector(qubit.One()),
			rtol:      1e-12,
			want: want{
				Probability: 1e-310,
				Trace:       1,
				State:       density.New(qubit.One()),
			},
		},
		{
			name: "subnormal probability spread across basis states",
			rho:  density.New(qubit.Zeros(2)),
			projector: observable.Projector(qubit.New(vector.New(
				complex(math.Sqrt(4*math.SmallestNonzeroFloat64), 0),
				0.8, 0.6, 0,
			))),
			atol: 1e-15,
			rtol: 1e-12,
			want: want{
				Probability: 4 * math.SmallestNonzeroFloat64,
				Trace:       1,
				State: density.New(qubit.New(vector.New(
					complex(math.Sqrt(4*math.SmallestNonzeroFloat64), 0),
					0.8, 0.6, 0,
				))),
			},
		},
		{
			name:      "subnormal probability with two qubits",
			rho:       density.New(qubit.From("0+")).BitFlip(1e-310, 0),
			projector: observable.Projector(qubit.One()).TensorProduct(gate.I()),
			rtol:      1e-12,
			want: want{
				Probability: 1e-310,
				Trace:       1,
				State:       density.New(qubit.From("1+")),
			},
		},
		{
			name:      "nearly orthogonal real states",
			rho:       density.New(qubit.Zero().RY(0.6, 0)),
			projector: observable.Projector(qubit.One().RY(0.6000001, 0)),
			rtol:      1e-8,
			atol:      1e-8,
			want: want{
				Probability: math.Pow(math.Sin(5e-8), 2),
				Trace:       1,
				State:       density.New(qubit.One().RY(0.6000001, 0)),
			},
		},
		{
			name:      "nearly orthogonal complex states",
			rho:       density.New(qubit.Zero().RX(0.6, 0)),
			projector: observable.Projector(qubit.One().RX(0.600001, 0)),
			rtol:      1e-8,
			atol:      1e-8,
			want: want{
				Probability: math.Pow(math.Sin(5e-7), 2),
				Trace:       1,
				State:       density.New(qubit.One().RX(0.600001, 0)),
			},
		},
		{
			name: "small off-diagonal block contributes to measurement probability",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed([]density.WeightedState{
					{Probability: 1 - 0x1p-53, Qubit: qubit.Zeros(2)},
					{Probability: 0x1p-53, Qubit: qubit.Zeros(2).H(0).CX(0, 1).X(1)},
				})
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			projector: observable.Projector(qubit.New(vector.New(
				1e-4,
				complex(math.Sqrt((1-1e-8)/2), 0),
				complex(math.Sqrt((1-1e-8)/2), 0),
				0,
			))),
			atol: 1e-14,
			rtol: 1e-12,
			want: want{
				Probability: (1-0x1p-53)*1e-8 + 0x1p-53*(1-1e-8),
				Trace:       1,
				State: density.New(qubit.New(vector.New(
					1e-4,
					complex(math.Sqrt((1-1e-8)/2), 0),
					complex(math.Sqrt((1-1e-8)/2), 0),
					0,
				))),
			},
		},
		{
			name: "empty density matrix",
			rho: func() *density.DensityMatrix {
				rho, err := density.NewMixed(nil)
				if err != nil {
					t.Fatal(err)
				}

				return rho
			}(),
			projector: observable.Projector(qubit.Zero()),
			wantErr:   density.ErrDimensionMismatch,
		},
		{
			name:      "dimension mismatch (1 vs 2 qubits)",
			rho:       density.New(qubit.Zeros(1)),
			projector: gate.I(2),
			wantErr:   density.ErrDimensionMismatch,
		},
		{
			name:      "dimension mismatch (2 vs 1 qubits)",
			rho:       density.New(qubit.Zeros(2)),
			projector: gate.I(1),
			wantErr:   density.ErrDimensionMismatch,
		},
	}

	for _, c := range cases {
		p, post, err := c.rho.Measure(c.projector)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: Measure: got %v, want %v", c.name, err, c.wantErr)
			continue
		}

		if err != nil {
			continue
		}

		if p < 0 || p > 1 {
			t.Errorf("%s: Measure probability=%v, want in [0, 1]", c.name, p)
		}

		if !epsilon.IsCloseF64(p, c.want.Probability, 0, c.rtol) {
			t.Errorf("%s: Measure probability=%v, want=%v", c.name, p, c.want.Probability)
		}

		if !post.IsHermitian(1e-14) {
			t.Errorf("%s: post-measurement state is not Hermitian", c.name)
		}

		if trace := post.Trace(); !epsilon.IsCloseF64(trace, c.want.Trace, 1e-14) {
			t.Errorf("%s: Measure trace=%v, want=%v", c.name, trace, c.want.Trace)
		}

		if got, want := post.Purity(), c.want.State.Purity(); !epsilon.IsCloseF64(got, want, 1e-14, c.rtol) {
			t.Errorf("%s: Measure purity=%v, want=%v", c.name, got, want)
		}

		if got := post.Expect(c.projector); !epsilon.IsCloseF64(got, c.want.Trace, 1e-14, 0) {
			t.Errorf("%s: repeated measurement probability=%v, want=%v", c.name, got, c.want.Trace)
		}

		if !post.Equal(c.want.State, c.atol, c.rtol) {
			t.Errorf("%s: Measure returned state %v, want %v", c.name, post, c.want.State)
		}
	}
}

func TestDensityMatrix_Measure_orthogonalRoundoff(t *testing.T) {
	cases := []struct {
		name      string
		rank      int
		rho       *density.DensityMatrix
		projector *matrix.Matrix
	}{
		{
			name:      "rank one at 0.3 radians",
			rank:      1,
			rho:       density.New(qubit.Zero().RY(0.3, 0)),
			projector: observable.Projector(qubit.One().RY(0.3, 0)),
		},
		{
			name:      "rank one at 0.6 radians",
			rank:      1,
			rho:       density.New(qubit.Zero().RY(0.6, 0)),
			projector: observable.Projector(qubit.One().RY(0.6, 0)),
		},
		{
			name:      "rank one at 1.2 radians",
			rank:      1,
			rho:       density.New(qubit.Zero().RY(1.2, 0)),
			projector: observable.Projector(qubit.One().RY(1.2, 0)),
		},
		{
			name: "rank two with cancellation in off-diagonal entries",
			rank: 2,
			rho: density.New(qubit.New(vector.New(
				-0.8, 0, 0.6*complex(math.Cos(0.4), 0), 0.6*complex(math.Sin(0.4), 0),
			))),
			projector: observable.Projector(qubit.New(vector.New(
				0.6, 0, 0.8*complex(math.Cos(0.4), 0), 0.8*complex(math.Sin(0.4), 0),
			))).Add(observable.Projector(qubit.New(vector.New(
				0, 0.8, -0.6*complex(math.Sin(0.4), 0), 0.6*complex(math.Cos(0.4), 0),
			)))),
		},
	}

	for _, c := range cases {
		p, post, err := c.rho.Measure(c.projector)
		if err != nil {
			t.Errorf("%s: Measure returned error %v, want nil", c.name, err)
			continue
		}

		if p < 0 || !epsilon.IsCloseF64(p, 0, 1e-30, 0) {
			t.Errorf("%s: Measure probability=%v, want near zero", c.name, p)
		}

		// Floating-point cancellation may leave a small positive probability.
		var wantTrace float64
		if p > 0 {
			wantTrace = 1
			if got := post.Expect(c.projector); !epsilon.IsOneF64(got, 1e-14) {
				t.Errorf("%s: repeated measurement probability=%v, want=1", c.name, got)
			}

			// A state supported on a rank-r projector has purity in [1/r, 1].
			minPurity := 1 / float64(c.rank)
			if got := post.Purity(); !(minPurity-1e-14 <= got && got <= 1+1e-14) {
				t.Errorf("%s: Measure purity=%v, want in [%v, 1]", c.name, got, minPurity)
			}
		}

		if got := post.Trace(); !epsilon.IsCloseF64(got, wantTrace, 1e-14) {
			t.Errorf("%s: Measure probability=%v, trace=%v, want=%v", c.name, p, got, wantTrace)
		}

		if !post.IsHermitian(1e-14) {
			t.Errorf("%s: post-measurement state is not Hermitian", c.name)
		}
	}
}
