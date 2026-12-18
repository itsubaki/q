package qubit

import (
	"math"
	"math/cmplx"
	"strings"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/math/rand"
	"github.com/itsubaki/q/math/vector"
)

// Qubit is a qubit.
type Qubit struct {
	n     int
	state *vector.Vector
	rand  func() float64 // Random number generator
}

// New returns a new qubit.
func New(v *vector.Vector) *Qubit {
	q := &Qubit{
		n:     number.Log2(len(v.Data)),
		state: v,
		rand:  rand.Float64,
	}

	q.Normalize()
	return q
}

// Zero returns a qubit in the zero state.
func Zero() *Qubit {
	return New(vector.New(1, 0))
}

// One returns a qubit in the one state.
func One() *Qubit {
	return New(vector.New(0, 1))
}

// Plus returns a qubit in the plus state.
// The plus state is defined as (|0> + |1>) / sqrt(2).
func Plus() *Qubit {
	return Zero().H(0)
}

// Minus returns a qubit in the minus state.
// The minus state is defined as (|0> - |1>) / sqrt(2).
func Minus() *Qubit {
	return One().H(0)
}

// Bloch returns a qubit from the given angles on the Bloch sphere.
func Bloch(theta, phi float64) *Qubit {
	cos := math.Cos(theta / 2)
	sin := math.Sin(theta / 2)
	phase := cmplx.Exp(complex(0, phi))

	alpha := complex(cos, 0)
	beta := phase * complex(sin, 0)
	return New(vector.New(alpha, beta))
}

// Zeros returns n qubits in the zero state.
func Zeros(n int) *Qubit {
	s := make([]complex128, 1<<n)
	s[0] = 1
	return New(vector.New(s...))
}

// Ones returns n qubits in the one state.
func Ones(n int) *Qubit {
	s := make([]complex128, 1<<n)
	s[(1<<n)-1] = 1
	return New(vector.New(s...))
}

// Pluses returns n qubits in the plus state.
func Pluses(n int) *Qubit {
	qb := Zeros(n)
	for i := range n {
		qb.H(i)
	}

	return qb
}

// Minuses returns n qubits in the minus state.
func Minuses(n int) *Qubit {
	qb := Ones(n)
	for i := range n {
		qb.H(i)
	}

	return qb
}

// From returns a new qubit from a binary string.
func From(binary string) *Qubit {
	var qb []*Qubit
	for _, c := range binary {
		switch c {
		case '0':
			qb = append(qb, Zero())
		case '1':
			qb = append(qb, One())
		case '+':
			qb = append(qb, Plus())
		case '-':
			qb = append(qb, Minus())
		}
	}

	return TensorProduct(qb...)
}

// Rand returns the random number generator.
func (q *Qubit) Rand() func() float64 {
	return q.rand
}

// SetRand sets the random number generator.
func (q *Qubit) SetRand(rand func() float64) {
	q.rand = rand
}

// NumQubits returns the number of qubits.
func (q *Qubit) NumQubits() int {
	return q.n
}

// Dim returns the dimension of q.
func (q *Qubit) Dim() int {
	return len(q.state.Data)
}

// IsZero returns true if q is in the zero state.
func (q *Qubit) IsZero(tol ...float64) bool {
	return q.Equal(Zero(), tol...)
}

// IsOne returns true if q is in the one state.
func (q *Qubit) IsOne(tol ...float64) bool {
	return q.Equal(One(), tol...)
}

// Amplitude returns the amplitude of q.
func (q *Qubit) Amplitude() []complex128 {
	return q.state.Data
}

// Probability returns the probability of q.
func (q *Qubit) Probability() []float64 {
	p := make([]float64, len(q.Amplitude()))
	for i, a := range q.Amplitude() {
		p[i] = math.Pow(cmplx.Abs(a), 2)
	}

	return p
}

// InnerProduct returns the inner product of q and qb.
func (q *Qubit) InnerProduct(qb *Qubit) complex128 {
	return q.state.InnerProduct(qb.state)
}

// OuterProduct returns the outer product of q and qb.
func (q *Qubit) OuterProduct(qb *Qubit) *matrix.Matrix {
	return q.state.OuterProduct(qb.state)
}

// TensorProduct returns the tensor product of q and qb.
func (q *Qubit) TensorProduct(qb *Qubit) *Qubit {
	q.n = q.n + qb.n
	q.state = q.state.TensorProduct(qb.state)
	return q
}

// Apply applies a list of gates to q.
func (q *Qubit) Apply(g ...*matrix.Matrix) *Qubit {
	for _, v := range g {
		q.state = q.state.Apply(v)
	}

	return q
}

// G applies a gate to the qubit at the given index.
func (q *Qubit) G(g *matrix.Matrix, idx int) {
	g0, g1, g2, g3 := g.Data[0], g.Data[1], g.Data[2], g.Data[3]

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = g0*a + g1*b
			q.state.Data[i+j+stride] = g2*a + g3*b
		}
	}
}

// U applies a unitary gate.
func (q *Qubit) U(theta, phi, lambda float64, idx int) *Qubit {
	cos := cmplx.Cos(complex(theta/2, 0))
	sin := cmplx.Sin(complex(theta/2, 0))

	e0 := cmplx.Exp(complex(0, phi))
	e1 := cmplx.Exp(complex(0, lambda))
	e2 := cmplx.Exp(complex(0, phi+lambda))

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = cos*a - e1*sin*b
			q.state.Data[i+j+stride] = e0*sin*a + e2*cos*b
		}
	}

	return q
}

// I applies I gate.
func (q *Qubit) I(idx int) *Qubit {
	return q
}

// H applies H gate.
func (q *Qubit) H(idx int) *Qubit {
	sqrt2 := complex(1/math.Sqrt2, 0) // avoid runtime.complex128div

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = (a + b) * sqrt2
			q.state.Data[i+j+stride] = (a - b) * sqrt2
		}
	}

	return q
}

// X applies X gate.
func (q *Qubit) X(idx int) *Qubit {
	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			q.state.Data[i+j], q.state.Data[i+j+stride] = q.state.Data[i+j+stride], q.state.Data[i+j]
		}
	}

	return q
}

// Y applies Y gate.
func (q *Qubit) Y(idx int) *Qubit {
	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = b * complex(0, -1)
			q.state.Data[i+j+stride] = a * complex(0, 1)
		}
	}

	return q
}

// Z applies Z gate.
func (q *Qubit) Z(idx int) *Qubit {
	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			q.state.Data[i+j+stride] *= -1
		}
	}

	return q
}

// R applies a phase rotation of theta.
func (q *Qubit) R(theta float64, idx int) *Qubit {
	mask := 1 << (q.NumQubits() - 1 - idx)

	phase := cmplx.Exp(complex(0, theta))
	for i := range q.Dim() {
		if (i & mask) == 0 {
			continue
		}

		q.state.Data[i] *= phase
	}

	return q
}

// S applies the S gate.
func (q *Qubit) S(idx int) *Qubit {
	return q.R(math.Pi/2, idx)
}

// T applies the T gate.
func (q *Qubit) T(idx int) *Qubit {
	return q.R(math.Pi/4, idx)
}

// RX applies the rotation around the X axis.
func (q *Qubit) RX(theta float64, idx int) *Qubit {
	cos := cmplx.Cos(complex(theta/2, 0))
	sin := cmplx.Sin(complex(theta/2, 0))

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = cos*a - 1i*sin*b
			q.state.Data[i+j+stride] = -1i*sin*a + cos*b
		}
	}

	return q
}

// RY applies the rotation around the Y axis.
func (q *Qubit) RY(theta float64, idx int) *Qubit {
	cos := cmplx.Cos(complex(theta/2, 0))
	sin := cmplx.Sin(complex(theta/2, 0))

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			a, b := q.state.Data[i+j], q.state.Data[i+j+stride]
			q.state.Data[i+j] = cos*a - 1*sin*b
			q.state.Data[i+j+stride] = sin*a + cos*b
		}
	}

	return q
}

// RZ applies the rotation around the Z axis.
func (q *Qubit) RZ(theta float64, idx int) *Qubit {
	e0 := cmplx.Exp(complex(0, -theta/2))
	e1 := cmplx.Exp(complex(0, theta/2))

	stride := 1 << (q.NumQubits() - 1 - idx)
	for i := 0; i < q.Dim(); i += 2 * stride {
		for j := range stride {
			q.state.Data[i+j] *= e0
			q.state.Data[i+j+stride] *= e1
		}
	}

	return q
}

// C applies a controlled gate.
func (q *Qubit) C(g *matrix.Matrix, control, target int) *Qubit {
	return q.Controlled(g, []int{control}, target)
}

// CU applies a controlled unitary operation.
func (q *Qubit) CU(theta, phi, lambda float64, control, target int) *Qubit {
	return q.ControlledU(theta, phi, lambda, []int{control}, target)
}

// CH applies the controlled-H gate.
func (q *Qubit) CH(control, target int) *Qubit {
	return q.ControlledH([]int{control}, target)
}

// CX applies the controlled-X gate.
func (q *Qubit) CX(control, target int) *Qubit {
	return q.ControlledX([]int{control}, target)
}

// CZ applies the controlled-Z gate.
func (q *Qubit) CZ(control, target int) *Qubit {
	return q.ControlledZ([]int{control}, target)
}

// CR applies a controlled rotation gate.
func (q *Qubit) CR(theta float64, control, target int) *Qubit {
	return q.ControlledR(theta, []int{control}, target)
}

// Controlled applies a controlled 2x2 unitary gate U to the target qubit.
func (q *Qubit) Controlled(g *matrix.Matrix, control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}
	tmask := 1 << (n - 1 - target)

	g0, g1, g2, g3 := g.Data[0], g.Data[1], g.Data[2], g.Data[3]
	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		j := i ^ tmask
		if i > j {
			continue
		}

		a, b := q.state.Data[i], q.state.Data[j]
		q.state.Data[i] = g0*a + g1*b
		q.state.Data[j] = g2*a + g3*b
	}

	return q
}

// ControlledU applies a controlled unitary operation.
func (q *Qubit) ControlledU(theta, phi, lambda float64, control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}
	tmask := 1 << (n - 1 - target)

	cos := cmplx.Cos(complex(theta/2, 0))
	sin := cmplx.Sin(complex(theta/2, 0))

	e0 := cmplx.Exp(complex(0, phi))
	e1 := cmplx.Exp(complex(0, lambda))
	e2 := cmplx.Exp(complex(0, phi+lambda))

	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		j := i ^ tmask
		if i > j {
			continue
		}

		a, b := q.state.Data[i], q.state.Data[j]
		q.state.Data[i] = cos*a - e1*sin*b
		q.state.Data[j] = e0*sin*a + e2*cos*b
	}

	return q
}

// ControlledH applies the controlled Hadamard gate.
func (q *Qubit) ControlledH(control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}
	tmask := 1 << (n - 1 - target)

	// iterate over all states
	sqrt2 := complex(1/math.Sqrt2, 0)
	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		j := i ^ tmask
		if i > j {
			continue
		}

		a, b := q.state.Data[i], q.state.Data[j]
		q.state.Data[i] = (a + b) * sqrt2
		q.state.Data[j] = (a - b) * sqrt2
	}

	return q
}

// ControlledX applies the controlled-X gate.
func (q *Qubit) ControlledX(control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}
	tmask := 1 << (n - 1 - target)

	// iterate over all states
	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		j := i ^ tmask
		if i > j {
			continue
		}

		// swap
		q.state.Data[i], q.state.Data[j] = q.state.Data[j], q.state.Data[i]
	}

	return q
}

// ControlledZ applies the controlled-Z gate.
func (q *Qubit) ControlledZ(control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}

	tmask := 1 << (n - 1 - target)

	// iterate over all states
	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		if (i & tmask) == tmask {
			q.state.Data[i] *= -1
		}
	}

	return q
}

// ControlledR applies a controlled rotation gate.
func (q *Qubit) ControlledR(theta float64, control []int, target int) *Qubit {
	n := q.NumQubits()

	var cmask int
	for _, c := range control {
		cmask |= 1 << (n - 1 - c)
	}
	tmask := 1 << (n - 1 - target)

	// iterate over all states
	phase := cmplx.Exp(complex(0, theta))
	for i := range q.Dim() {
		if (i & cmask) != cmask {
			continue
		}

		if (i & tmask) == tmask {
			q.state.Data[i] *= phase
		}
	}

	return q
}

// ControlledApply applies g jointly to target when all control qubits are one.
// g must be a 2^k x 2^k matrix, where k is len(target).
func (q *Qubit) ControlledApply(g *matrix.Matrix, control, target []int) *Qubit {
	n, k := q.NumQubits(), len(target)

	var cmask int
	for _, c := range control {
		bit := 1 << (n - 1 - c)
		cmask |= bit
	}

	var tmask int
	for _, t := range target {
		bit := 1 << (n - 1 - t)
		tmask |= bit
	}

	// Map local basis indices to state-vector offsets in the given target order.
	dim := 1 << k
	offsets := make([]int, dim)
	for j, t := range target {
		bit := 1 << (n - 1 - t)
		for i := range dim {
			if i&(1<<(k-1-j)) != 0 {
				offsets[i] |= bit
			}
		}
	}

	input := make([]complex128, dim)
	for base := range q.Dim() {
		if base&tmask != 0 || base&cmask != cmask {
			continue
		}

		// Save the entire block before writing any output amplitudes.
		for i, offset := range offsets {
			input[i] = q.state.Data[base|offset]
		}

		for row, offset := range offsets {
			var sum complex128
			for col := range dim {
				sum += g.Data[row*dim+col] * input[col]
			}

			q.state.Data[base|offset] = sum
		}
	}

	return q
}

// Swap swaps the states of two qubits.
func (q *Qubit) Swap(i, j int) *Qubit {
	if i == j {
		return q
	}

	n := q.NumQubits()
	imask := 1 << (n - 1 - i)
	jmask := 1 << (n - 1 - j)

	for k := range q.Dim() {
		ibit := (k & imask) >> (n - 1 - i)
		jbit := (k & jmask) >> (n - 1 - j)

		if ibit == jbit {
			continue
		}

		l := k ^ (imask | jmask)
		if k > l {
			continue
		}

		q.state.Data[k], q.state.Data[l] = q.state.Data[l], q.state.Data[k]
	}

	return q
}

// Set sets the state vector of q and normalizes it.
func (q *Qubit) Set(state *vector.Vector) {
	q.n = number.Log2(len(state.Data))
	q.state = state
	q.Normalize()
}

// Measure returns the measured qubit.
func (q *Qubit) Measure(idx int) *Qubit {
	n := q.NumQubits()
	mask := 1 << (n - 1 - idx)

	var prob [2]float64
	for i, a := range q.state.Data {
		bit := (i & mask) >> (n - 1 - idx)
		prob[bit] += real(a)*real(a) + imag(a)*imag(a)
	}

	collapse := func(q *Qubit, result int) {
		for i := range q.Dim() {
			if ((i & mask) >> (n - 1 - idx)) == result {
				continue
			}

			q.state.Data[i] = 0
		}

		q.Normalize()
	}

	// Account for roundoff in the total probability before sampling.
	if q.rand() < prob[0]/(prob[0]+prob[1]) {
		collapse(q, 0)
		return Zero()
	}

	collapse(q, 1)
	return One()
}

// Normalize normalizes q.
func (q *Qubit) Normalize() *Qubit {
	// Scale components before squaring. Even the magnitude of a complex
	// amplitude can overflow when both components are finite.
	var scale float64
	for _, a := range q.state.Data {
		scale = max(scale, math.Abs(real(a)), math.Abs(imag(a)))
	}

	state := vector.Zero(q.Dim())
	var sum float64
	for i, a := range q.state.Data {
		x, y := real(a)/scale, imag(a)/scale
		state.Data[i] = complex(x, y)
		sum += x*x + y*y
	}

	norm := complex(1/math.Sqrt(sum), 0)
	for i := range state.Data {
		state.Data[i] *= norm
	}

	q.state = state
	return q
}

// Clone returns a copy of q.
func (q *Qubit) Clone() *Qubit {
	return &Qubit{
		n:     q.n,
		state: q.state.Clone(),
		rand:  q.rand,
	}
}

// Equal returns true if q and qb are equal.
func (q *Qubit) Equal(qb *Qubit, tol ...float64) bool {
	return q.state.Equal(qb.state, tol...)
}

// BinaryString measures the quantum state and returns its binary string representation.
func (q *Qubit) BinaryString() string {
	c := q.Clone()
	var sb strings.Builder
	for i := range q.NumQubits() {
		if c.Measure(i).IsZero() {
			sb.WriteByte('0')
			continue
		}

		sb.WriteByte('1')
	}

	return sb.String()
}

// String returns the string representation of q.
func (q *Qubit) String() string {
	return q.state.String()
}

// State returns the state of the qubit at the given index.
// If no index is provided, it returns the state vector of all qubits.
func (q *Qubit) State(idx ...[]int) []State {
	n := q.NumQubits()
	if len(idx) < 1 {
		idx = make([][]int, 1)
		idx[0] = make([]int, n)
		for i := range n {
			idx[0][i] = i
		}
	}

	var state []State
	for i, a := range q.Amplitude() {
		amp, isZero := round(a)
		if isZero {
			continue
		}

		var binary []string
		for _, j := range idx {
			binary = append(binary, bits(n, i, j))
		}

		state = append(state, NewState(amp, binary...))
	}

	return state
}

func round(a complex128, tol ...float64) (complex128, bool) {
	rz := epsilon.IsZeroF64(math.Abs(real(a)), tol...)
	iz := epsilon.IsZeroF64(math.Abs(imag(a)), tol...)
	if rz && iz {
		return complex(0, 0), true
	}

	if rz {
		a = complex(0, imag(a))
	}

	if iz {
		a = complex(real(a), 0)
	}

	return a, false
}

func bits(n, i int, idx []int) string {
	bits := make([]byte, len(idx))
	for k, j := range idx {
		if (i & (1 << (n - 1 - j))) == 0 {
			bits[k] = '0'
			continue
		}

		bits[k] = '1'
	}

	return string(bits)
}

func TensorProduct(qb ...*Qubit) *Qubit {
	q := qb[0].Clone()
	for i := 1; i < len(qb); i++ {
		q = q.TensorProduct(qb[i])
	}

	return q
}
