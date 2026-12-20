package gate

import (
	"math"
	"math/cmplx"

	"github.com/itsubaki/q/math/matrix"
)

// Theta returns 2*pi/2^k.
// k must be >= 0.
func Theta(k int) float64 {
	return math.Ldexp(2*math.Pi, -k)
}

// New returns a new gate.
func New(v ...[]complex128) *matrix.Matrix {
	return matrix.New(v...)
}

// U returns a unitary gate.
func U(theta, phi, lambda float64) *matrix.Matrix {
	v := complex(theta/2, 0)
	cos, sin := cmplx.Cos(v), cmplx.Sin(v)
	// Adding the angles can lose the smaller angle or overflow.
	e0 := cmplx.Exp(complex(0, phi))
	e1 := cmplx.Exp(complex(0, lambda))
	e2 := e0 * e1

	return matrix.New(
		[]complex128{cos, -sin * e1},
		[]complex128{sin * e0, cos * e2},
	)
}

// SU returns a special unitary gate.
func SU(theta, phi, lambda float64) *matrix.Matrix {
	phase := cmplx.Exp(complex(0, -phi/2)) * cmplx.Exp(complex(0, -lambda/2))
	return U(theta, phi, lambda).Mul(phase)
}

// ABC returns alpha, A, B, C such that ABC = I, exp(i * alpha) * AXBXC = U(theta, phi, lambda).
// The phase alpha is defined modulo 2*pi.
func ABC(theta, phi, lambda float64) (float64, *matrix.Matrix, *matrix.Matrix, *matrix.Matrix) {
	// Reduce large angles before adding or subtracting them. RZ has period 4*pi.
	if math.Abs(phi) > 2*math.Pi {
		phi = 2 * cmplx.Phase(cmplx.Exp(complex(0, phi/2)))
	}

	if math.Abs(lambda) > 2*math.Pi {
		lambda = 2 * cmplx.Phase(cmplx.Exp(complex(0, lambda/2)))
	}

	alpha := (phi + lambda) / 2
	A := matrix.MatMul(RZ(phi), RY(theta/2))
	B := matrix.MatMul(RY(-theta/2), RZ(-(lambda+phi)/2))
	C := RZ((lambda - phi) / 2)
	return alpha, A, B, C
}

// I returns an identity gate.
func I(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{1, 0},
		[]complex128{0, 1},
	), n...)
}

// X returns a Pauli-X gate.
func X(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	), n...)
}

// Y returns a Pauli-Y gate.
func Y(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{0, -1i},
		[]complex128{1i, 0},
	), n...)
}

// Z returns a Pauli-Z gate.
func Z(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{1, 0},
		[]complex128{0, -1},
	), n...)
}

// H returns a Hadamard gate.
func H(n ...int) *matrix.Matrix {
	v := complex(1/math.Sqrt2, 0)
	return matrix.TensorProductN(matrix.New(
		[]complex128{v, v},
		[]complex128{v, -1 * v},
	), n...)
}

// S returns an S gate.
func S(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{1, 0},
		[]complex128{0, 1i},
	), n...)
}

// T returns a T gate.
func T(n ...int) *matrix.Matrix {
	return matrix.TensorProductN(matrix.New(
		[]complex128{1, 0},
		[]complex128{0, cmplx.Exp(1i * math.Pi / 4)},
	), n...)
}

// R returns a rotation gate.
// R(Theta(k)) = [[1, 0], [0, exp(2 * pi * i / 2^k)]].
func R(theta float64) *matrix.Matrix {
	return matrix.New(
		[]complex128{1, 0},
		[]complex128{0, cmplx.Exp(complex(0, theta))},
	)
}

// RX returns a rotation gate around the X axis.
func RX(theta float64) *matrix.Matrix {
	v := complex(theta/2, 0)
	cos, sin := cmplx.Cos(v), cmplx.Sin(v)
	return matrix.New(
		[]complex128{cos, -1i * sin},
		[]complex128{-1i * sin, cos},
	)
}

// RY returns a rotation gate around the Y axis.
func RY(theta float64) *matrix.Matrix {
	v := complex(theta/2, 0)
	cos, sin := cmplx.Cos(v), cmplx.Sin(v)
	return matrix.New(
		[]complex128{cos, -1 * sin},
		[]complex128{sin, cos},
	)
}

// RZ returns a rotation gate around the Z axis.
func RZ(theta float64) *matrix.Matrix {
	v := complex(0, theta/2)
	return matrix.New(
		[]complex128{cmplx.Exp(-1 * v), 0},
		[]complex128{0, cmplx.Exp(v)},
	)
}

// C returns a controlled-U gate.
func C(u *matrix.Matrix, n int, c int, t int) *matrix.Matrix {
	return MC(u, n, []int{c}, []int{t})
}

// CU returns a controlled-U gate.
func CU(theta, phi, lambda float64, n, c, t int) *matrix.Matrix {
	return MCU(theta, phi, lambda, n, []int{c}, t)
}

// CX returns a controlled-NOT gate.
func CX(n, c, t int) *matrix.Matrix {
	return MCX(n, []int{c}, t)
}

// CZ returns a controlled-Z gate.
func CZ(n, c, t int) *matrix.Matrix {
	return MCZ(n, []int{c}, t)
}

// CH returns a controlled-Hadamard gate.
func CH(n, c, t int) *matrix.Matrix {
	return MCH(n, []int{c}, t)
}

// CS returns a controlled-S gate.
func CS(n, c, t int) *matrix.Matrix {
	return MCS(n, []int{c}, t)
}

// CR returns a controlled-R gate.
func CR(theta float64, n, c, t int) *matrix.Matrix {
	return MCR(theta, n, []int{c}, t)
}

// MCU returns a gate that applies U to t when all controls are one.
func MCU(theta, phi, lambda float64, n int, c []int, t int) *matrix.Matrix {
	return MC(U(theta, phi, lambda), n, c, []int{t})
}

// MCX returns a controlled-NOT gate.
func MCX(n int, c []int, t int) *matrix.Matrix {
	var mask int
	for _, b := range c {
		mask |= (1 << (n - 1 - b))
	}

	s := 1 << n
	perm := make([]int, s)
	for i := range s {
		perm[i] = i
		if (i & mask) == mask {
			perm[i] = i ^ (1 << (n - 1 - t))
		}
	}

	data, id := make([][]complex128, s), I(n)
	for i, j := range perm {
		data[j] = id.Row(i)
	}

	return matrix.New(data...)
}

// MCZ returns a controlled-Z gate.
func MCZ(n int, c []int, t int) *matrix.Matrix {
	var mask int
	for _, b := range c {
		mask |= (1 << (n - 1 - b))
	}

	g := I(n)
	for i := range 1 << n {
		if (i&mask) == mask && (i&(1<<(n-1-t))) != 0 {
			g.MulAt(i, i, -1)
		}
	}

	return g
}

// MCH returns a gate that applies H to t when all controls are one.
func MCH(n int, c []int, t int) *matrix.Matrix {
	return MC(H(), n, c, []int{t})
}

// MCS returns a controlled-S gate.
func MCS(n int, c []int, t int) *matrix.Matrix {
	var mask int
	for _, b := range c {
		mask |= (1 << (n - 1 - b))
	}

	g := I(n)
	for i := range 1 << n {
		if (i&mask) == mask && (i&(1<<(n-1-t))) != 0 {
			g.MulAt(i, i, 1i)
		}
	}

	return g
}

// MCR returns a controlled-R gate.
func MCR(theta float64, n int, c []int, t int) *matrix.Matrix {
	// exp(i * theta)
	e := cmplx.Exp(complex(0, theta))

	var mask int
	for _, b := range c {
		mask |= (1 << (n - 1 - b))
	}

	g := I(n)
	for i := range 1 << n {
		if (i&mask) == mask && (i&(1<<(n-1-t))) != 0 {
			g.MulAt(i, i, e)
		}
	}

	return g
}

// MC returns the n-qubit gate that applies u jointly to target when all control qubits are one.
// The first target is the most significant bit of u.
// u must be a 2^k x 2^k unitary matrix, where k is len(target).
func MC(u *matrix.Matrix, n int, control, target []int) *matrix.Matrix {
	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}

	// Build the basis offsets from the least significant target to the most significant.
	var tmask int
	offsets := make([]int, 1<<len(target))
	for j := range target {
		t := target[len(target)-1-j]
		bit := 1 << (n - 1 - t)
		tmask |= bit
		size := 1 << j

		for i := range size {
			offsets[size+i] = offsets[i] | bit
		}
	}

	g := matrix.Identity(1 << n)
	for base := range g.Rows {
		if base&tmask != 0 || base&cmask != cmask {
			continue
		}

		for row, r := range offsets {
			for col, c := range offsets {
				g.Set(base|r, base|c, u.At(row, col))
			}
		}
	}

	return g
}

// CNOT is an alias for CX.
func CNOT(n, c, t int) *matrix.Matrix {
	return MCX(n, []int{c}, t)
}

// CCNOT returns a controlled-controlled-NOT gate.
func CCNOT(n, c0, c1, t int) *matrix.Matrix {
	return MCX(n, []int{c0, c1}, t)
}

// Swap returns a swap gate, or the identity gate if c and t are equal.
func Swap(n, c, t int) *matrix.Matrix {
	if c == t {
		return I(n)
	}

	return matrix.Apply(
		CNOT(n, c, t),
		CNOT(n, t, c),
		CNOT(n, c, t),
	)
}

// QFT returns the gate for the quantum Fourier transform.
func QFT(n int) *matrix.Matrix {
	g := I(n)

	for i := range n {
		h := make([]*matrix.Matrix, n)
		for j := range n {
			if i == j {
				h[j] = H()
				continue
			}

			h[j] = I()
		}

		g = g.Apply(matrix.TensorProduct(h...))

		k := 2
		for j := i + 1; j < n; j++ {
			g = g.Apply(CR(Theta(k), n, j, i))
			k++
		}
	}

	return g
}

// TensorProduct returns the tensor product of u at the specified indices over n qubits.
// For zero qubits, it returns the 1x1 identity matrix.
func TensorProduct(u *matrix.Matrix, n int, idx []int) *matrix.Matrix {
	if n == 0 {
		return matrix.Identity(1)
	}

	target := make(map[int]bool)
	for _, i := range idx {
		target[i] = true
	}

	g := I()
	if _, ok := target[0]; ok {
		g = u
	}

	for i := 1; i < n; i++ {
		if _, ok := target[i]; ok {
			g = g.TensorProduct(u)
			continue
		}

		g = g.TensorProduct(I())
	}

	return g
}
