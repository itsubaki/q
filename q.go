package q

import (
	"slices"
	"sort"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/qubit"
)

// Theta returns 2*pi/2^k.
// k must be >= 0.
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

// New returns a new quantum computing simulator with zero qubits.
func New() *Q {
	return &Q{
		qb: qubit.Zeros(0),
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
	q.qb.C(g, control.Index(), target.Index())
	return q
}

// CU applies a controlled unitary operation.
func (q *Q) CU(theta, phi, lambda float64, control, target Qubit) *Q {
	q.qb.CU(theta, phi, lambda, control.Index(), target.Index())
	return q
}

// CX applies the CNOT gate.
func (q *Q) CX(control, target Qubit) *Q {
	q.qb.CX(control.Index(), target.Index())
	return q
}

// CZ applies the controlled-Z gate.
func (q *Q) CZ(control, target Qubit) *Q {
	q.qb.CZ(control.Index(), target.Index())
	return q
}

// CH applies the controlled-Hadamard gate.
func (q *Q) CH(control, target Qubit) *Q {
	q.qb.CH(control.Index(), target.Index())
	return q
}

// CS applies the controlled-S gate.
func (q *Q) CS(control, target Qubit) *Q {
	q.qb.CS(control.Index(), target.Index())
	return q
}

// CR applies the controlled-R gate.
func (q *Q) CR(theta float64, control, target Qubit) *Q {
	q.qb.CR(theta, control.Index(), target.Index())
	return q
}

// MCU applies U to target when all control qubits are one.
func (q *Q) MCU(theta, phi, lambda float64, control []Qubit, target Qubit) *Q {
	q.qb.MCU(theta, phi, lambda, Index(control...), target.Index())
	return q
}

// MCX flips target when all control qubits are one.
func (q *Q) MCX(control []Qubit, target Qubit) *Q {
	q.qb.MCX(Index(control...), target.Index())
	return q
}

// MCH applies H to target when all control qubits are one.
func (q *Q) MCH(control []Qubit, target Qubit) *Q {
	q.qb.MCH(Index(control...), target.Index())
	return q
}

// MCZ applies Z to target when all control qubits are one.
func (q *Q) MCZ(control []Qubit, target Qubit) *Q {
	q.qb.MCZ(Index(control...), target.Index())
	return q
}

// MCS applies S to target when all control qubits are one.
func (q *Q) MCS(control []Qubit, target Qubit) *Q {
	q.qb.MCS(Index(control...), target.Index())
	return q
}

// MCR applies R to target when all control qubits are one.
func (q *Q) MCR(theta float64, control []Qubit, target Qubit) *Q {
	q.qb.MCR(theta, Index(control...), target.Index())
	return q
}

// MC applies g jointly to target when all control qubits are one.
// The first target is the most significant bit of g.
// g must be a 2^k x 2^k unitary matrix, where k is len(target).
func (q *Q) MC(g *matrix.Matrix, control, target []Qubit) *Q {
	q.qb.MC(g, Index(control...), Index(target...))
	return q
}

// CNOT applies the CNOT gate.
func (q *Q) CNOT(control, target Qubit) *Q {
	return q.MCX([]Qubit{control}, target)
}

// CCNOT applies the CCNOT gate.
func (q *Q) CCNOT(control0, control1, target Qubit) *Q {
	return q.MCX([]Qubit{control0, control1}, target)
}

// CCCNOT flips target when all three controls are one.
func (q *Q) CCCNOT(control0, control1, control2, target Qubit) *Q {
	return q.MCX([]Qubit{control0, control1, control2}, target)
}

// CCZ applies the CCZ gate with two controls.
func (q *Q) CCZ(control0, control1, target Qubit) *Q {
	return q.MCZ([]Qubit{control0, control1}, target)
}

// CCCZ applies the CCCZ gate with three controls.
func (q *Q) CCCZ(control0, control1, control2, target Qubit) *Q {
	return q.MCZ([]Qubit{control0, control1, control2}, target)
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

	idx := make([]int, len(s))
	for i := range idx {
		idx[i] = i
	}

	sort.SliceStable(idx, func(i, j int) bool {
		return s[idx[i]].Probability() > s[idx[j]].Probability()
	})

	idx = idx[:min(n, len(s))]
	slices.Sort(idx)

	top := make([]qubit.State, len(idx))
	for i, j := range idx {
		top[i] = s[j]
	}

	return top
}

func Trunc(s []qubit.State, eps ...float64) []qubit.State {
	if len(eps) == 0 {
		eps = []float64{epsilon.MachineEpsilon}
	}

	truncated := make([]qubit.State, 0, len(s))
	for _, state := range s {
		if state.Probability() < eps[0] {
			continue
		}

		truncated = append(truncated, state)
	}

	return truncated
}
