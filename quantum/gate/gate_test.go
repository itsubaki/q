package gate_test

import (
	"fmt"
	"math"
	"math/cmplx"
	"testing"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/quantum/gate"
)

func ExampleX() {
	g := gate.X()
	for _, r := range g.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (1+0i)]
	// [(1+0i) (0+0i)]
}

func ExampleX_x2() {
	g := gate.X(2)
	for _, r := range g.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleH() {
	g := gate.H()
	for _, r := range g.Seq2() {
		fmt.Printf("%.4v\n", r)
	}

	// Output:
	// [(0.7071+0i) (0.7071+0i)]
	// [(0.7071+0i) (-0.7071+0i)]
}

func ExampleH_h2() {
	g := gate.H(2)
	for _, r := range g.Seq2() {
		fmt.Printf("%.4v\n", r)
	}

	// Output:
	// [(0.5+0i) (0.5+0i) (0.5+0i) (0.5+0i)]
	// [(0.5+0i) (-0.5+0i) (0.5+0i) (-0.5+0i)]
	// [(0.5+0i) (0.5+0i) (-0.5+0i) (-0.5+0i)]
	// [(0.5+0i) (-0.5+0i) (-0.5+0i) (0.5-0i)]
}

func ExampleCNOT() {
	g := gate.CNOT(2, 0, 1)
	for _, r := range g.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
}

func ExampleSwap() {
	g := gate.Swap(2, 0, 1)
	for _, r := range g.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
}

func ExampleTensorProduct() {
	for _, r := range gate.TensorProduct(gate.X(), 2, []int{1}).Seq2() {
		fmt.Printf("%.4v\n", r)
	}
	fmt.Println()

	for _, r := range gate.TensorProduct(gate.X(), 2, []int{0}).Seq2() {
		fmt.Printf("%.4v\n", r)
	}

	// Output:
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	//
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
}

func ExampleSU() {
	det := func(m *matrix.Matrix) complex128 {
		return m.Data[0]*m.Data[3] - m.Data[1]*m.Data[2]
	}

	u := gate.U(math.Pi/4, math.Pi/2, math.Pi/8)
	su := gate.SU(math.Pi/4, math.Pi/2, math.Pi/8)

	fmt.Printf("%.4f\n", det(u))
	fmt.Printf("%.4f\n", det(su)) // det(su) should be 1

	usud := matrix.MatMul(u, su.Dagger())
	fmt.Println(usud.Mul(1 / usud.Data[0]).Equal(gate.I()))

	// Output:
	// (-0.3827+0.9239i)
	// (1.0000+0.0000i)
	// true
}

func ExampleABC() {
	theta, phi, lambda := math.Pi/2, math.Pi/4, math.Pi/8

	alpha, a, b, c := gate.ABC(theta, phi, lambda)
	fmt.Println(matrix.MatMul(a, b, c).Equal(gate.I()))

	axbxc := matrix.MatMul(a, gate.X(), b, gate.X(), c)
	fmt.Println(axbxc.Equal(gate.SU(theta, phi, lambda)))

	axbxcp := axbxc.Mul(cmplx.Exp(complex(0, alpha)))
	fmt.Println(axbxcp.Equal(gate.U(theta, phi, lambda)))

	// Output:
	// true
	// true
	// true
}

func FuzzABC(f *testing.F) {
	f.Add(0.0, 0.0, 0.0)
	f.Add(math.Pi, math.Pi, math.Pi)
	f.Add(math.Pi/2, math.Pi/4, math.Pi/8)

	f.Fuzz(func(t *testing.T, theta, phi, lambda float64) {
		alpha, a, b, c := gate.ABC(theta, phi, lambda)
		if !matrix.MatMul(a, b, c).Equal(gate.I()) {
			t.Fatalf("ABC != I (theta=%v phi=%v lambda=%v)", theta, phi, lambda)
		}

		phase := cmplx.Exp(complex(0, alpha))
		axbxc := matrix.MatMul(a, gate.X(), b, gate.X(), c).Mul(phase)
		if !axbxc.Equal(gate.U(theta, phi, lambda)) {
			t.Fatalf("AXBXC != U (theta=%v phi=%v lambda=%v)", theta, phi, lambda)
		}
	})
}

func TestTheta(t *testing.T) {
	cases := []struct {
		k    int
		want float64
	}{
		{
			k:    2,
			want: math.Pi / 2,
		},
		{
			k:    1024,
			want: 2 * math.Pi * 0x1p-1024,
		},
		{
			k:    1076,
			want: 2 * math.SmallestNonzeroFloat64,
		},
		{
			k:    1078,
			want: 0,
		},
	}

	for _, c := range cases {
		if got := gate.Theta(c.k); got != c.want {
			t.Errorf("k=%d, got=%v, want=%v", c.k, got, c.want)
		}
	}
}

func TestU(t *testing.T) {
	cases := []struct {
		name               string
		theta, phi, lambda float64
		want               *matrix.Matrix
	}{
		{
			name:   "identity",
			theta:  0,
			phi:    0,
			lambda: 0,
			want:   gate.I(),
		},
		{
			name:   "Pauli X",
			theta:  math.Pi,
			phi:    0,
			lambda: math.Pi,
			want:   gate.X(),
		},
		{
			name:   "Pauli Y",
			theta:  math.Pi,
			phi:    math.Pi / 2,
			lambda: math.Pi / 2,
			want:   gate.Y(),
		},
		{
			name:   "Pauli Z from phi",
			theta:  0,
			phi:    math.Pi,
			lambda: 0,
			want:   gate.Z(),
		},
		{
			name:   "Pauli Z from lambda",
			theta:  0,
			phi:    0,
			lambda: math.Pi,
			want:   gate.Z(),
		},
		{
			name:   "Hadamard",
			theta:  math.Pi / 2,
			phi:    0,
			lambda: math.Pi,
			want:   gate.H(),
		},
		{
			name:   "X rotation",
			theta:  math.Pi / 4,
			phi:    -1 * math.Pi / 2,
			lambda: math.Pi / 2,
			want:   gate.RX(math.Pi / 4),
		},
		{
			name:   "Y rotation",
			theta:  math.Pi / 4,
			phi:    0,
			lambda: 0,
			want:   gate.RY(math.Pi / 4),
		},
		{
			name:   "small phase lost in sum",
			theta:  math.Pi / 2,
			phi:    1e16,
			lambda: 1,
			want:   matrix.MatMul(gate.R(1e16), gate.RY(math.Pi/2), gate.R(1)),
		},
		{
			name:   "phase sum overflows",
			theta:  math.Pi / 2,
			phi:    math.MaxFloat64,
			lambda: math.MaxFloat64,
			want:   matrix.MatMul(gate.R(math.MaxFloat64), gate.RY(math.Pi/2), gate.R(math.MaxFloat64)),
		},
	}

	for _, c := range cases {
		got := gate.U(c.theta, c.phi, c.lambda)
		if !got.IsUnitary(1e-12) {
			t.Errorf("%s: U is not unitary", c.name)
		}

		if !got.Equal(c.want, 1e-12) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestSU(t *testing.T) {
	cases := []struct {
		name   string
		theta  float64
		phi    float64
		lambda float64
		want   complex128
	}{
		{
			name:   "identity",
			theta:  0,
			phi:    0,
			lambda: 0,
			want:   1,
		},
		{
			name:   "ordinary angles",
			theta:  math.Pi / 3,
			phi:    math.Pi / 4,
			lambda: math.Pi / 8,
			want:   1,
		},
		{
			name:   "small phase lost in sum",
			theta:  math.Pi / 2,
			phi:    1e16,
			lambda: 1,
			want:   1,
		},
		{
			name:   "phase sum overflows",
			theta:  math.Pi / 2,
			phi:    math.MaxFloat64,
			lambda: math.MaxFloat64,
			want:   1,
		},
	}

	for _, c := range cases {
		su := gate.SU(c.theta, c.phi, c.lambda)
		if !su.IsUnitary(1e-12) {
			t.Errorf("%s: SU is not unitary", c.name)
		}

		m := su.Data
		if det := m[0]*m[3] - m[1]*m[2]; !epsilon.IsClose(det, c.want, 1e-12) {
			t.Errorf("%s: determinant=%v, want=%v", c.name, det, c.want)
		}
	}
}

func TestABC(t *testing.T) {
	type want struct {
		U  *matrix.Matrix
		SU *matrix.Matrix
	}

	cases := []struct {
		name   string
		theta  float64
		phi    float64
		lambda float64
		want   want
	}{
		{
			name:   "identity",
			theta:  0,
			phi:    0,
			lambda: 0,
			want: want{
				U:  gate.I(),
				SU: gate.I(),
			},
		},
		{
			name:   "ordinary angles",
			theta:  math.Pi / 3,
			phi:    math.Pi / 4,
			lambda: math.Pi / 8,
			want: want{
				U:  gate.U(math.Pi/3, math.Pi/4, math.Pi/8),
				SU: gate.SU(math.Pi/3, math.Pi/4, math.Pi/8),
			},
		},
		{
			name:   "small phase lost in sum",
			theta:  math.Pi / 2,
			phi:    1e16,
			lambda: 1,
			want: want{
				U:  gate.U(math.Pi/2, 1e16, 1),
				SU: gate.SU(math.Pi/2, 1e16, 1),
			},
		},
		{
			name:   "phase sum overflows",
			theta:  math.Pi / 2,
			phi:    math.MaxFloat64,
			lambda: math.MaxFloat64,
			want: want{
				U:  gate.U(math.Pi/2, math.MaxFloat64, math.MaxFloat64),
				SU: gate.SU(math.Pi/2, math.MaxFloat64, math.MaxFloat64),
			},
		},
		{
			name:   "phase difference overflows",
			theta:  math.Pi / 2,
			phi:    -math.MaxFloat64,
			lambda: math.MaxFloat64,
			want: want{
				U:  gate.U(math.Pi/2, -math.MaxFloat64, math.MaxFloat64),
				SU: gate.SU(math.Pi/2, -math.MaxFloat64, math.MaxFloat64),
			},
		},
	}

	for _, tc := range cases {
		alpha, a, b, c := gate.ABC(tc.theta, tc.phi, tc.lambda)
		if !matrix.MatMul(a, b, c).IsIdentity(1e-12) {
			t.Errorf("%s: ABC != I", tc.name)
		}

		axbxc := matrix.MatMul(a, gate.X(), b, gate.X(), c)
		if !axbxc.Equal(tc.want.SU, 1e-12) {
			t.Errorf("%s: AXBXC != SU", tc.name)
		}

		if got := axbxc.Mul(cmplx.Exp(complex(0, alpha))); !got.Equal(tc.want.U, 1e-12) {
			t.Errorf("%s: got=%v, want=%v", tc.name, got, tc.want.U)
		}
	}
}

func TestSwap(t *testing.T) {
	cases := []struct {
		name string
		n    int
		c    int
		t    int
		want *matrix.Matrix
	}{
		{
			name: "same index on one qubit",
			n:    1,
			c:    0,
			t:    0,
			want: matrix.Identity(2),
		},
		{
			name: "same index on multiple qubits",
			n:    3,
			c:    1,
			t:    1,
			want: matrix.Identity(8),
		},
		{
			name: "distinct indices",
			n:    2,
			c:    0,
			t:    1,
			want: matrix.Identity(4).Swap(1, 2),
		},
	}

	for _, c := range cases {
		if got := gate.Swap(c.n, c.c, c.t); !got.Equal(c.want, 0) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestC(t *testing.T) {
	cases := []struct {
		u                  *matrix.Matrix
		n, control, target int
		want               *matrix.Matrix
	}{
		{
			u:       gate.I(),
			n:       2,
			control: 0,
			target:  1,
			want:    gate.I(2),
		},
		{
			u:       gate.X(),
			n:       2,
			control: 0,
			target:  1,
			want:    gate.CNOT(2, 0, 1),
		},
		{
			u:       gate.Z(),
			n:       2,
			control: 0,
			target:  1,
			want:    gate.CZ(2, 0, 1),
		},
		{
			u:       gate.S(),
			n:       2,
			control: 0,
			target:  1,
			want:    gate.CS(2, 0, 1),
		},
		{
			u:       gate.R(gate.Theta(4)),
			n:       2,
			control: 0,
			target:  1,
			want:    gate.CR(gate.Theta(4), 2, 0, 1),
		},
		{
			u:       gate.X(),
			n:       3,
			control: 0,
			target:  2,
			want:    gate.CNOT(3, 0, 2),
		},
		{
			u:       gate.X(),
			n:       3,
			control: 0,
			target:  1,
			want:    gate.CNOT(3, 0, 1),
		},
		{
			u:       gate.X(),
			n:       3,
			control: 1,
			target:  0,
			want:    gate.CNOT(3, 1, 0),
		},
		{
			u:       gate.U(math.Pi, 0, math.Pi),
			n:       3,
			control: 1,
			target:  0,
			want:    gate.CNOT(3, 1, 0),
		},
		{
			u:       gate.U(0.3, 0.5, 0.7),
			n:       3,
			control: 2,
			target:  0,
			want:    gate.CU(0.3, 0.5, 0.7, 3, 2, 0),
		},
		{
			u:       gate.H(),
			n:       3,
			control: 0,
			target:  2,
			want:    gate.CH(3, 0, 2),
		},
	}

	for _, c := range cases {
		if got := gate.C(c.u, c.n, c.control, c.target); !got.Equal(c.want) {
			t.Errorf("C(%v, %d, %d, %d) = %v, want %v", c.u, c.n, c.control, c.target, got, c.want)
		}
	}
}

func TestMC(t *testing.T) {
	cases := []struct {
		u       *matrix.Matrix
		n       int
		control []int
		target  []int
		want    *matrix.Matrix
	}{
		{
			u:       gate.I(),
			n:       2,
			control: []int{0},
			target:  []int{1},
			want:    gate.I(2),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{1, 2},
			target:  []int{0},
			want:    gate.CCNOT(3, 1, 2, 0),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{2, 1},
			target:  []int{0},
			want:    gate.CCNOT(3, 2, 1, 0),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{0, 2},
			target:  []int{1},
			want:    gate.CCNOT(3, 0, 2, 1),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{2, 0},
			target:  []int{1},
			want:    gate.CCNOT(3, 2, 0, 1),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{0, 1},
			target:  []int{2},
			want:    gate.CCNOT(3, 0, 1, 2),
		},
		{
			u:       gate.X(),
			n:       3,
			control: []int{1, 0},
			target:  []int{2},
			want:    gate.CCNOT(3, 1, 0, 2),
		},
		{
			u:       gate.U(0.3, 0.5, 0.7),
			n:       3,
			control: []int{2, 0},
			target:  []int{1},
			want:    gate.MCU(0.3, 0.5, 0.7, 3, []int{2, 0}, 1),
		},
		{
			u:       gate.H(),
			n:       3,
			control: []int{0, 2},
			target:  []int{1},
			want:    gate.MCH(3, []int{0, 2}, 1),
		},
		{
			u:       gate.CX(2, 0, 1),
			n:       3,
			control: []int{0},
			target:  []int{1, 2},
			want:    gate.CCNOT(3, 0, 1, 2),
		},
		{
			u:       gate.CX(2, 0, 1),
			n:       3,
			control: []int{0},
			target:  []int{2, 1},
			want:    gate.CCNOT(3, 0, 2, 1),
		},
		{
			u:       gate.CX(2, 0, 1),
			n:       5,
			control: []int{1, 3},
			target:  []int{4, 0},
			want:    gate.MCX(5, []int{1, 3, 4}, 0),
		},
		{
			u:       matrix.TensorProduct(gate.U(0.3, 0.5, 0.7), gate.H()),
			n:       3,
			control: nil,
			target:  []int{2, 0},
			want:    matrix.TensorProduct(gate.H(), gate.I(), gate.U(0.3, 0.5, 0.7)),
		},
	}

	for _, c := range cases {
		if got := gate.MC(c.u, c.n, c.control, c.target); !got.Equal(c.want) {
			t.Errorf("control=%v, target=%v: got=%v, want=%v", c.control, c.target, got, c.want)
		}
	}
}

func TestMatrix_IsHermitian_gates(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in:   gate.H(),
			want: true,
		},
		{
			in:   gate.X(),
			want: true,
		},
		{
			in:   gate.Y(),
			want: true,
		},
		{
			in:   gate.Z(),
			want: true,
		},
		{
			in: gate.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsHermitian(); got != c.want {
			t.Errorf("%v.IsHermitian() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_IsUnitary_gates(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in:   gate.I(),
			want: true,
		},
		{
			in:   gate.H(),
			want: true,
		},
		{
			in:   gate.X(),
			want: true,
		},
		{
			in:   gate.Y(),
			want: true,
		},
		{
			in:   gate.Z(),
			want: true,
		},
		{
			in:   gate.U(1, 2, 3),
			want: true,
		},
		{
			in:   gate.R(gate.Theta(4)),
			want: true,
		},
		{
			in:   gate.RX(1.23),
			want: true,
		},
		{
			in:   gate.RY(1.23),
			want: true,
		},
		{
			in:   gate.RZ(1.23),
			want: true,
		},
		{
			in:   gate.MCS(2, []int{0}, 1),
			want: true,
		},
		{
			in:   gate.MCR(gate.Theta(4), 2, []int{0}, 1),
			want: true,
		},
		{
			in:   gate.CS(2, 0, 1),
			want: true,
		},
		{
			in:   gate.CR(gate.Theta(4), 2, 0, 1),
			want: true,
		},
		{
			in:   gate.QFT(2),
			want: true,
		},
		{
			in: gate.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsUnitary(); got != c.want {
			t.Errorf("IsUnitary(%v): got=%v, want=%v", c.in, got, c.want)
		}
	}
}

func TestMatrix_Trace_gates(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want complex128
	}{
		{
			in:   gate.I(),
			want: complex(2, 0),
		},
		{
			in:   gate.H(),
			want: complex(0, 0),
		},
		{
			in:   gate.X(),
			want: complex(0, 0),
		},
		{
			in:   gate.Y(),
			want: complex(0, 0),
		},
		{
			in:   gate.Z(),
			want: complex(0, 0),
		},
	}

	for _, c := range cases {
		got := c.in.Trace()
		if got != c.want {
			t.Errorf("%v.Trace() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_multiQubitGates(t *testing.T) {
	cases := []struct {
		name  string
		build func() *matrix.Matrix
		want  *matrix.Matrix
	}{
		{
			name: "CNOT(3, 2, 0)",
			build: func() *matrix.Matrix {
				return gate.CNOT(3, 2, 0)
			},
			want: gate.CX(3, 2, 0),
		},
		{
			name: "TensorProduct(gate.X(), 0, nil)",
			build: func() *matrix.Matrix {
				return gate.TensorProduct(gate.X(), 0, nil)
			},
			want: matrix.Identity(1),
		},
		{
			name: "CZ(3, 0, 2)",
			build: func() *matrix.Matrix {
				return gate.CZ(3, 0, 2)
			},
			want: gate.New(
				[]complex128{1, 0, 0, 0, 0, 0, 0, 0},
				[]complex128{0, 1, 0, 0, 0, 0, 0, 0},
				[]complex128{0, 0, 1, 0, 0, 0, 0, 0},
				[]complex128{0, 0, 0, 1, 0, 0, 0, 0},
				[]complex128{0, 0, 0, 0, 1, 0, 0, 0},
				[]complex128{0, 0, 0, 0, 0, -1, 0, 0},
				[]complex128{0, 0, 0, 0, 0, 0, 1, 0},
				[]complex128{0, 0, 0, 0, 0, 0, 0, -1},
			),
		},
		{
			name: "CNOT(3, 0, 2)",
			build: func() *matrix.Matrix {
				return gate.CNOT(3, 0, 2)
			},
			want: gate.New(
				[]complex128{1, 0, 0, 0, 0, 0, 0, 0},
				[]complex128{0, 1, 0, 0, 0, 0, 0, 0},
				[]complex128{0, 0, 1, 0, 0, 0, 0, 0},
				[]complex128{0, 0, 0, 1, 0, 0, 0, 0},
				[]complex128{0, 0, 0, 0, 0, 1, 0, 0},
				[]complex128{0, 0, 0, 0, 1, 0, 0, 0},
				[]complex128{0, 0, 0, 0, 0, 0, 0, 1},
				[]complex128{0, 0, 0, 0, 0, 0, 1, 0},
			),
		},
		{
			name: "CCNOT(3, 0, 1, 2)",
			build: func() *matrix.Matrix {
				return gate.CCNOT(3, 0, 1, 2)
			},
			want: func() *matrix.Matrix {
				g := make([]*matrix.Matrix, 13)
				g[0] = matrix.TensorProduct(gate.I(2), gate.H(1))
				g[1] = matrix.TensorProduct(gate.I(1), gate.CNOT(2, 0, 1))
				g[2] = matrix.TensorProduct(gate.I(2), gate.T(1).Dagger())
				g[3] = gate.CNOT(3, 0, 2)
				g[4] = matrix.TensorProduct(gate.I(2), gate.T(1))
				g[5] = matrix.TensorProduct(gate.I(1), gate.CNOT(2, 0, 1))
				g[6] = matrix.TensorProduct(gate.I(2), gate.T(1).Dagger())
				g[7] = gate.CNOT(3, 0, 2)
				g[8] = matrix.TensorProduct(gate.I(1), gate.T(1).Dagger(), gate.T(1))
				g[9] = matrix.TensorProduct(gate.CNOT(2, 0, 1), gate.H(1))
				g[10] = matrix.TensorProduct(gate.I(1), gate.T(1).Dagger(), gate.I(1))
				g[11] = matrix.TensorProduct(gate.CNOT(2, 0, 1), gate.I(1))
				g[12] = matrix.TensorProduct(gate.T(1), gate.S(1), gate.I(1))

				w := gate.I(3)
				for _, v := range g {
					w = w.Apply(v)
				}

				return w
			}(),
		},
		{
			name: "MCX(2, []int{0}, 1)",
			build: func() *matrix.Matrix {
				return gate.MCX(2, []int{0}, 1)
			},
			want: func() *matrix.Matrix {
				g0 := matrix.TensorProduct(gate.I().Add(gate.Z()), gate.I())
				g1 := matrix.TensorProduct(gate.I().Sub(gate.Z()), gate.X())
				return g0.Add(g1).Mul(0.5)
			}(),
		},
	}

	for _, c := range cases {
		if got := c.build(); !got.Equal(c.want) {
			t.Errorf("%s = %v, want %v", c.name, got, c.want)
		}
	}
}
