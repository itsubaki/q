package q

import (
	"slices"
	"sort"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/qubit"
)

// Theta returns 2*pi/2^k.
// It requires k >= 0.
func Theta(k int) float64 {
	return gate.Theta(k)
}

// Qubit is a quantum bit.
type Qubit int

// Index returns the index of q.
func (q Qubit) Index() int {
	return int(q)
}

// Index returns the indices of the given qubits.
func Index(qb ...Qubit) []int {
	idx := make([]int, len(qb))
	for i := range qb {
		idx[i] = qb[i].Index()
	}

	return idx
}

// Q is a quantum computing simulator.
type Q struct {
	qb *qubit.Qubit
}

// New returns a new quantum computing simulator.
func New() *Q {
	return &Q{
		qb: qubit.New(vector.New()),
	}
}

// New appends a new qubit and returns its index.
func (q *Q) New(v ...complex128) Qubit {
	if q.NumQubits() == 0 {
		qb := qubit.New(vector.New(v...))
		qb.SetRand(q.qb.Rand())
		q.qb = qb
		return Qubit(0)
	}

	q.qb.TensorProduct(qubit.New(vector.New(v...)))
	return Qubit(q.NumQubits() - 1)
}

// SetRand sets the random number generator.
func (q *Q) SetRand(rand func() float64) {
	q.qb.SetRand(rand)
}

// Zero returns a qubit in the zero state.
func (q *Q) Zero() Qubit {
	return q.New(1, 0)
}

// One returns a qubit in the one state.
func (q *Q) One() Qubit {
	return q.New(0, 1)
}

// Plus returns a qubit in the plus state.
// The plus state is defined as (|0> + |1>) / sqrt(2).
func (q *Q) Plus() Qubit {
	qb := q.Zero()
	q.H(qb)
	return qb
}

// Minus returns a qubit in the minus state.
// The minus state is defined as (|0> - |1>) / sqrt(2).
func (q *Q) Minus() Qubit {
	qb := q.One()
	q.H(qb)
	return qb
}

// Zeros returns n qubits in the zero state.
func (q *Q) Zeros(n int) []Qubit {
	qb := make([]Qubit, n)
	for i := range n {
		qb[i] = q.Zero()
	}

	return qb
}

// Ones returns n qubits in the one state.
func (q *Q) Ones(n int) []Qubit {
	qb := make([]Qubit, n)
	for i := range n {
		qb[i] = q.One()
	}

	return qb
}

// Pluses returns n qubits in the plus state.
func (q *Q) Pluses(n int) []Qubit {
	qb := make([]Qubit, n)
	for i := range n {
		qb[i] = q.Plus()
	}

	return qb
}

// Minuses returns n qubits in the minus state.
func (q *Q) Minuses(n int) []Qubit {
	qb := make([]Qubit, n)
	for i := range n {
		qb[i] = q.Minus()
	}

	return qb
}

// From returns a new qubit from a binary string.
func (q *Q) From(binary string) []Qubit {
	var qb []Qubit
	for _, b := range binary {
		switch b {
		case '0':
			qb = append(qb, q.Zero())
		case '1':
			qb = append(qb, q.One())
		case '+':
			qb = append(qb, q.Plus())
		case '-':
			qb = append(qb, q.Minus())
		}
	}

	return qb
}

// NumQubits returns the number of qubits.
func (q *Q) NumQubits() int {
	return q.qb.NumQubits()
}

// Amplitude returns the amplitudes of the qubits.
func (q *Q) Amplitude() []complex128 {
	return q.qb.Amplitude()
}

// Probability returns the probabilities of the qubits.
func (q *Q) Probability() []float64 {
	return q.qb.Probability()
}

// Reset sets the given qubits to the zero state.
func (q *Q) Reset(qb ...Qubit) {
	for i := range qb {
		if q.Measure(qb[i]).IsOne() {
			q.X(qb[i])
		}
	}
}

// Apply applies a list of gates to the qubits.
func (q *Q) Apply(g ...*matrix.Matrix) *Q {
	q.qb.Apply(g...)
	return q
}

// G applies a gate.
func (q *Q) G(g *matrix.Matrix, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.G(g, qb[i].Index())
	}

	return q
}

// U applies the U gate.
func (q *Q) U(theta, phi, lambda float64, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.U(theta, phi, lambda, qb[i].Index())
	}

	return q
}

// I applies the I gate.
func (q *Q) I(qb ...Qubit) *Q {
	return q
}

// X applies the X gate.
func (q *Q) X(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.X(qb[i].Index())
	}

	return q
}

// Y applies the Y gate.
func (q *Q) Y(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.Y(qb[i].Index())
	}

	return q
}

// Z applies the Z gate.
func (q *Q) Z(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.Z(qb[i].Index())
	}

	return q
}

// H applies the H gate.
func (q *Q) H(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.H(qb[i].Index())
	}

	return q
}

// S applies the S gate.
func (q *Q) S(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.S(qb[i].Index())
	}

	return q
}

// T applies the T gate.
func (q *Q) T(qb ...Qubit) *Q {
	for i := range qb {
		q.qb.T(qb[i].Index())
	}

	return q
}

// R applies the R gate with theta.
func (q *Q) R(theta float64, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.R(theta, qb[i].Index())
	}

	return q
}

// RX applies the RX gate with theta.
func (q *Q) RX(theta float64, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.RX(theta, qb[i].Index())
	}

	return q
}

// RY applies the RY gate with theta.
func (q *Q) RY(theta float64, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.RY(theta, qb[i].Index())
	}

	return q
}

// RZ applies the RZ gate with theta.
func (q *Q) RZ(theta float64, qb ...Qubit) *Q {
	for i := range qb {
		q.qb.RZ(theta, qb[i].Index())
	}

	return q
}

// C applies a controlled operation with g.
func (q *Q) C(g *matrix.Matrix, control, target Qubit) *Q {
	return q.Controlled(g, []Qubit{control}, []Qubit{target})
}

// CU applies a controlled unitary operation.
func (q *Q) CU(theta, phi, lambda float64, control, target Qubit) *Q {
	return q.ControlledU(theta, phi, lambda, []Qubit{control}, []Qubit{target})
}

// CX applies the CNOT gate.
func (q *Q) CX(control, target Qubit) *Q {
	return q.ControlledNot([]Qubit{control}, []Qubit{target})
}

// CNOT applies the CNOT gate.
func (q *Q) CNOT(control, target Qubit) *Q {
	return q.ControlledNot([]Qubit{control}, []Qubit{target})
}

// CCNOT applies the CCNOT gate.
func (q *Q) CCNOT(control0, control1, target Qubit) *Q {
	return q.ControlledNot([]Qubit{control0, control1}, []Qubit{target})
}

// CCCNOT applies the CCCNOT gate.
func (q *Q) CCCNOT(control0, control1, control2, target Qubit) *Q {
	return q.ControlledNot([]Qubit{control0, control1, control2}, []Qubit{target})
}

// CZ applies the controlled-Z gate.
func (q *Q) CZ(control, target Qubit) *Q {
	return q.ControlledZ([]Qubit{control}, []Qubit{target})
}

// CCZ applies the CCZ gate with two controls.
func (q *Q) CCZ(control0, control1, target Qubit) *Q {
	return q.ControlledZ([]Qubit{control0, control1}, []Qubit{target})
}

// CR applies the controlled-R gate.
func (q *Q) CR(theta float64, control, target Qubit) *Q {
	return q.ControlledR(theta, []Qubit{control}, []Qubit{target})
}

// Controlled applies a controlled operation with g.
func (q *Q) Controlled(g *matrix.Matrix, control, target []Qubit) *Q {
	for i := range target {
		q.qb.Controlled(g, Index(control...), target[i].Index())
	}

	return q
}

// ControlledU applies a controlled unitary operation.
func (q *Q) ControlledU(theta, phi, lambda float64, control, target []Qubit) *Q {
	for i := range target {
		q.qb.ControlledU(theta, phi, lambda, Index(control...), target[i].Index())
	}

	return q
}

// ControlledH applies the controlled-Hadamard gate.
func (q *Q) ControlledH(control, target []Qubit) *Q {
	for i := range target {
		q.qb.ControlledH(Index(control...), target[i].Index())
	}

	return q
}

// ControlledX applies the CNOT gate.
func (q *Q) ControlledX(control, target []Qubit) *Q {
	for i := range target {
		q.qb.ControlledX(Index(control...), target[i].Index())
	}

	return q
}

// ControlledZ applies the controlled-Z gate.
func (q *Q) ControlledZ(control, target []Qubit) *Q {
	for i := range target {
		q.qb.ControlledZ(Index(control...), target[i].Index())
	}

	return q
}

// ControlledR applies the controlled-R gate.
func (q *Q) ControlledR(theta float64, control, target []Qubit) *Q {
	for i := range target {
		q.qb.ControlledR(theta, Index(control...), target[i].Index())
	}

	return q
}

// ControlledNot applies the CNOT gate.
func (q *Q) ControlledNot(control, target []Qubit) *Q {
	return q.ControlledX(control, target)
}

// ControlledApply applies g jointly to target when all control qubits are one.
// g must be a 2^k x 2^k matrix, where k is len(target).
func (q *Q) ControlledApply(g *matrix.Matrix, control, target []Qubit) *Q {
	q.qb.ControlledApply(g, Index(control...), Index(target...))
	return q
}

// Swap applies the swap gate.
func (q *Q) Swap(qb0, qb1 Qubit) *Q {
	q.qb.Swap(qb0.Index(), qb1.Index())
	return q
}

// CondX applies the X gate if condition is true.
func (q *Q) CondX(condition bool, qb ...Qubit) *Q {
	if condition {
		return q.X(qb...)
	}

	return q
}

// CondZ applies the Z gate if condition is true.
func (q *Q) CondZ(condition bool, qb ...Qubit) *Q {
	if condition {
		return q.Z(qb...)
	}

	return q
}

// Cond applies g if condition is true.
func (q *Q) Cond(condition bool, g *matrix.Matrix, qb ...Qubit) *Q {
	if condition {
		return q.G(g, qb...)
	}

	return q
}

// M returns the measured state of the given qubits.
func (q *Q) M(qb ...Qubit) *qubit.Qubit {
	return q.Measure(qb...)
}

// Measure returns the measured state of the given qubits.
func (q *Q) Measure(qb ...Qubit) *qubit.Qubit {
	if len(qb) < 1 {
		qb = make([]Qubit, q.NumQubits())
		for i := range qb {
			qb[i] = Qubit(i)
		}
	}

	m := make([]*qubit.Qubit, len(qb))
	for i := range qb {
		m[i] = q.qb.Measure(qb[i].Index())
	}

	return qubit.TensorProduct(m...)
}

// Clone returns a copy of q.
func (q *Q) Clone() *Q {
	return &Q{
		qb: q.qb.Clone(),
	}
}

// Qubit returns the internal qubit.
func (q *Q) Qubit() *qubit.Qubit {
	return q.qb
}

// String returns the string representation of q.
func (q *Q) String() string {
	return q.qb.String()
}

// State returns the states of the given qubits.
func (q *Q) State(reg ...any) []qubit.State {
	var idx [][]int
	for _, r := range reg {
		switch r := r.(type) {
		case Qubit:
			idx = append(idx, []int{r.Index()})
		case []Qubit:
			idx = append(idx, Index(r...))
		}
	}

	return q.qb.State(idx...)
}

// Top returns the top n states by probability without modifying s.
// If n < 0, it returns s.
func Top(s []qubit.State, n int) []qubit.State {
	if n < 0 {
		return s
	}

	s = slices.Clone(s)
	sort.Slice(s, func(i, j int) bool {
		return s[i].Probability() > s[j].Probability()
	})

	return s[:min(n, len(s))]
}
