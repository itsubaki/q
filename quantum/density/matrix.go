package density

import (
	"errors"
	"iter"
	"math"
	"math/bits"

	"github.com/itsubaki/q/math/eigen"
	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/math/svd"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/qubit"
)

// ErrDimensionMismatch indicates that the inputs have different dimensions.
var ErrDimensionMismatch = errors.New("dimension mismatch")

// DensityMatrix represents a quantum state in the density matrix formalism.
type DensityMatrix struct {
	rho    *matrix.Matrix
	factor *matrix.Matrix // X such that rho = X X†, retains small probabilities after rotation
}

// New returns a density matrix constructed from a pure state represented by a qubit.
func New(qb *qubit.Qubit) *DensityMatrix {
	return &DensityMatrix{
		rho:    qb.OuterProduct(qb),
		factor: matrix.New(qb.Amplitude()).Transpose(),
	}
}

// NewMixed returns a density matrix constructed from a set of states.
// It returns ErrDimensionMismatch if the states have different dimensions.
// An empty set returns a 0x0 matrix.
func NewMixed(states []WeightedState) (*DensityMatrix, error) {
	if len(states) == 0 {
		return &DensityMatrix{
			rho:    matrix.New(),
			factor: matrix.New(),
		}, nil
	}

	n := states[0].Qubit.Dim()
	for _, s := range states[1:] {
		if s.Qubit.Dim() != n {
			return nil, ErrDimensionMismatch
		}
	}

	rho := matrix.Zero(n, n)
	x := matrix.Zero(n, len(states))
	for j, s := range Normalize(states) {
		scale := complex(math.Sqrt(s.Probability), 0)
		for i, z := range s.Qubit.Amplitude() {
			x.Set(i, j, scale*z)
		}

		op := s.OuterProduct().Mul(complex(s.Probability, 0))
		rho = rho.Add(op)
	}

	return &DensityMatrix{
		rho:    rho,
		factor: compact(x),
	}, nil
}

// At returns the value at (i, j).
func (m *DensityMatrix) At(i, j int) complex128 {
	return m.rho.At(i, j)
}

// Seq2 returns copies of the rows so callers cannot invalidate the factor.
func (m *DensityMatrix) Seq2() iter.Seq2[int, []complex128] {
	return func(yield func(int, []complex128) bool) {
		for i, row := range m.rho.Seq2() {
			if !yield(i, append([]complex128(nil), row...)) {
				return
			}
		}
	}
}

// Dim returns the dimension of the density matrix.
func (m *DensityMatrix) Dim() (rows int, cols int) {
	return m.rho.Dim()
}

// IsPure returns true if the density matrix is pure.
func (m *DensityMatrix) IsPure(tol ...float64) bool {
	return epsilon.IsOneF64(m.Purity(), tol...)
}

// IsMixed returns true if the density matrix is mixed.
func (m *DensityMatrix) IsMixed(tol ...float64) bool {
	return !m.IsPure(tol...)
}

// IsHermitian returns true if the density matrix is Hermitian.
func (m *DensityMatrix) IsHermitian(tol ...float64) bool {
	return m.rho.IsHermitian(tol...)
}

// NumQubits returns the number of qubits.
func (m *DensityMatrix) NumQubits() int {
	p, _ := m.Dim()
	return number.Log2(p)
}

// Expect returns the expectation value of the given observable.
func (m *DensityMatrix) Expect(observable *matrix.Matrix) float64 {
	return real(matrix.MatMul(m.rho, observable).Trace())
}

// Trace returns the trace of the density matrix.
func (m *DensityMatrix) Trace() float64 {
	return real(m.rho.Trace())
}

// Purity returns the purity of the density matrix, defined as tr(rho^2).
func (m *DensityMatrix) Purity() float64 {
	return real(matrix.MatMul(m.rho, m.rho).Trace())
}

// TraceDistance returns the trace distance between two density matrices.
func (m *DensityMatrix) TraceDistance(sigma *DensityMatrix) (float64, error) {
	if !m.rho.EqualDim(sigma.rho) {
		return 0, ErrDimensionMismatch
	}

	_, d, err := eigen.Jacobi(m.rho.Sub(sigma.rho))
	if err != nil {
		return 0, err
	}

	var tr float64
	for i := range d.Rows {
		tr += math.Abs(real(d.At(i, i)))
	}

	return 0.5 * tr, nil
}

// Fidelity returns the fidelity between two density matrices.
// The fidelity is defined as F(rho, sigma) = tr(sqrt(sqrt(rho) * sigma * sqrt(rho))).
func (m *DensityMatrix) Fidelity(sigma *DensityMatrix) (float64, error) {
	if !m.rho.EqualDim(sigma.rho) {
		return 0, ErrDimensionMismatch
	}

	// For rho = X X† and sigma = Y Y†, F is the trace norm of X† Y.
	_, s, _, err := svd.Jacobi(m.factor.Dagger().MatMul(sigma.factor))
	if err != nil {
		return 0, err
	}

	var f float64
	for _, sv := range s {
		f += sv
	}

	return f, nil
}

// FidelitySquared returns the squared fidelity between two density matrices.
func (m *DensityMatrix) FidelitySquared(sigma *DensityMatrix) (float64, error) {
	fidelity, err := m.Fidelity(sigma)
	if err != nil {
		return 0, err
	}

	return fidelity * fidelity, nil
}

// VonNeumannEntropy returns the von Neumann entropy of the density matrix.
func (m *DensityMatrix) VonNeumannEntropy() (float64, error) {
	_, s, _, err := svd.Jacobi(m.factor)
	if err != nil {
		return 0, err
	}

	if len(s) == 1 && math.Abs(s[0]-1) <= float64(m.rho.Rows)*epsilon.MachineEpsilon {
		return 0, nil
	}

	var entropy float64
	for _, sv := range s {
		entropy -= 2 * sv * sv * math.Log2(sv)
	}

	return max(0, entropy), nil
}

// RelativeEntropy returns the quantum relative entropy in bits.
// It returns +Inf if the total weight outside the support of sigma
// exceeds n times machine epsilon, where n is the matrix dimension.
// Support is estimated from the weighted state vectors. Very nearly
// dependent vectors may be indistinguishable from dependent ones.
func (m *DensityMatrix) RelativeEntropy(sigma *DensityMatrix) (float64, error) {
	if !m.rho.EqualDim(sigma.rho) {
		return 0, ErrDimensionMismatch
	}

	u, s, _, err := svd.Jacobi(sigma.factor)
	if err != nil {
		return 0, err
	}

	// For rho = X X† the squared row norms of U† X give the weights
	// in sigma's eigenbasis. Compute the residual directly to avoid
	// subtracting nearly equal probabilities.
	proj := u.Dagger().MatMul(m.factor)
	if u.Cols < u.Rows {
		residual := m.factor.Sub(u.MatMul(proj))
		outside := squaredNorm(residual.Data)
		if outside > float64(u.Rows)*epsilon.MachineEpsilon {
			return math.Inf(1), nil
		}
	}

	var cross float64
	for i, sv := range s {
		w := squaredNorm(proj.Row(i))
		cross -= 2 * w * math.Log2(sv)
	}

	entropy, err := m.VonNeumannEntropy()
	if err != nil {
		return 0, err
	}

	return max(0, cross-entropy), nil
}

// TensorProduct returns the tensor product of two density matrices.
func (m *DensityMatrix) TensorProduct(n *DensityMatrix) *DensityMatrix {
	return &DensityMatrix{
		rho:    m.rho.TensorProduct(n.rho),
		factor: m.factor.TensorProduct(n.factor),
	}
}

// Clone returns a copy of m.
func (m *DensityMatrix) Clone() *DensityMatrix {
	return &DensityMatrix{
		rho:    m.rho.Clone(),
		factor: m.factor.Clone(),
	}
}

// Measure returns the probability and post-measurement density matrix
// for the outcome represented by the orthogonal projector P.
// The caller must ensure that P² = P and P† = P.
//
// A computed probability of zero returns a zero matrix. For any positive
// probability, even one caused by roundoff, the returned state is normalized.
// The returned probability is capped at 1 to account for roundoff.
//
// For very rare outcomes, roundoff can dominate the probability and distort
// the relative weights within a projected subspace of dimension greater than one.
func (m *DensityMatrix) Measure(projector *matrix.Matrix) (float64, *DensityMatrix, error) {
	if !m.rho.EqualDim(projector) {
		return 0, nil, ErrDimensionMismatch
	}

	a := projector.MatMul(projector.MatMul(m.factor))

	var scale float64
	for _, z := range a.Data {
		scale = max(scale, math.Abs(real(z)), math.Abs(imag(z)))
	}

	if scale == 0 {
		return 0, &DensityMatrix{
			rho:    matrix.ZeroLike(m.rho),
			factor: matrix.Zero(m.rho.Rows, 0),
		}, nil
	}

	for i, z := range a.Data {
		a.Data[i] = complex(real(z)/scale, imag(z)/scale)
	}

	rho := matrix.MatMul(a, a.Dagger())
	tr := real(rho.Trace())
	p := tr * scale * scale
	if p == 0 {
		return 0, &DensityMatrix{
			rho:    matrix.ZeroLike(m.rho),
			factor: matrix.Zero(m.rho.Rows, 0),
		}, nil
	}

	for i, z := range rho.Data {
		rho.Data[i] = complex(real(z)/tr, imag(z)/tr)
	}

	return min(1, p), &DensityMatrix{
		rho:    rho,
		factor: a.Mul(complex(1/math.Sqrt(tr), 0)),
	}, nil
}

// PartialTrace returns the density matrix obtained by tracing out the specified qubits.
// Indices must be in [0, n), where n is the number of qubits in the matrix.
// Duplicate indices are ignored. Tracing out all qubits returns a 1x1 matrix
// containing the trace of the original matrix.
func (m *DensityMatrix) PartialTrace(qb ...int) *DensityMatrix {
	n := m.NumQubits()

	var mask int
	for _, q := range qb {
		mask |= 1 << (n - 1 - q)
	}

	p, q := m.Dim()
	d := 1 << (n - bits.OnesCount(uint(mask)))
	rho := matrix.Zero(d, d)
	x := matrix.Zero(d, p/d*m.factor.Cols)
	for i := range p {
		ti, ki := split(i, n, mask)
		copy(x.Row(ki)[ti*m.factor.Cols:], m.factor.Row(i))

		for j := range q {
			tj, kj := split(j, n, mask)
			if ti != tj {
				continue
			}

			rho.AddAt(ki, kj, m.At(i, j))
		}
	}

	return &DensityMatrix{
		rho:    rho,
		factor: compact(x),
	}
}

// TraceOut is an alias for PartialTrace.
func (m *DensityMatrix) TraceOut(qb ...int) *DensityMatrix {
	return m.PartialTrace(qb...)
}

// Pauli returns the density matrix after applying a Pauli channel to the specified qubits.
func (m *DensityMatrix) Pauli(px, py, pz float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.Pauli(px, py, pz, q)
	}, qb...)
}

// Depolarizing returns the density matrix after applying a depolarizing channel to the specified qubits.
func (m *DensityMatrix) Depolarizing(p float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.Depolarizing(p, q)
	}, qb...)
}

// AmplitudeDamping returns the density matrix after applying an amplitude damping channel to the specified qubits.
func (m *DensityMatrix) AmplitudeDamping(gamma float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.AmplitudeDamping(gamma, q)
	}, qb...)
}

// PhaseDamping returns the density matrix after applying a phase damping channel to the specified qubits.
func (m *DensityMatrix) PhaseDamping(gamma float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.PhaseDamping(gamma, q)
	}, qb...)
}

// Flip returns the density matrix after applying a flip channel to the specified qubits.
func (m *DensityMatrix) Flip(p float64, u *matrix.Matrix, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.Flip(p, u, q)
	}, qb...)
}

// BitFlip returns the density matrix after applying a bit flip channel to the specified qubits.
func (m *DensityMatrix) BitFlip(p float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.BitFlip(p, q)
	}, qb...)
}

// PhaseFlip returns the density matrix after applying a phase flip channel to the specified qubits.
func (m *DensityMatrix) PhaseFlip(p float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.PhaseFlip(p, q)
	}, qb...)
}

// BitPhaseFlip returns the density matrix after applying a bit-phase flip channel to the specified qubits.
func (m *DensityMatrix) BitPhaseFlip(p float64, qb ...int) *DensityMatrix {
	return m.applyChannelFunc(func(q int) channel.ChannelFunc {
		return channel.BitPhaseFlip(p, q)
	}, qb...)
}

// ApplyChannelFunc returns the density matrix after applying a quantum channel.
func (m *DensityMatrix) ApplyChannelFunc(fn ...channel.ChannelFunc) *DensityMatrix {
	if len(fn) == 0 {
		return m.Clone()
	}

	out := m
	for _, f := range fn {
		out = out.ApplyChannel(f(out.NumQubits()))
	}

	return out
}

// ApplyChannel returns the density matrix after applying the channels in order.
// Each channel must have at least one Kraus operator.
// If no channels are given, it returns a copy of m.
func (m *DensityMatrix) ApplyChannel(ch ...*channel.Channel) *DensityMatrix {
	if len(ch) == 0 {
		return m.Clone()
	}

	out := m.ApplyKraus(ch[0].Kraus...)
	for _, ch := range ch[1:] {
		out = out.ApplyKraus(ch.Kraus...)
	}

	return out
}

// Apply returns the density matrix after applying a unitary operator.
func (m *DensityMatrix) Apply(u *matrix.Matrix) *DensityMatrix {
	return m.ApplyKraus(u)
}

// ApplyKraus returns the density matrix after applying a set of Kraus operators.
// At least one Kraus operator must be provided.
func (m *DensityMatrix) ApplyKraus(ops ...*matrix.Matrix) *DensityMatrix {
	if len(ops) == 0 {
		return m.Clone()
	}

	n := ops[0].Rows
	rho := matrix.Zero(n, n)
	x := matrix.Zero(n, len(ops)*m.factor.Cols)
	for j, k := range ops {
		for i, row := range k.MatMul(m.factor).Seq2() {
			copy(x.Row(i)[j*m.factor.Cols:], row)
		}

		rho = rho.Add(matrix.MatMul(k, m.rho, k.Dagger()))
	}

	return &DensityMatrix{
		rho:    rho,
		factor: compact(x),
	}
}

// Equal compares the stored matrix entries. Two matrices can round to the
// same entries while their factors retain different small probabilities.
func (m *DensityMatrix) Equal(sigma *DensityMatrix, tol ...float64) bool {
	return m.rho.Equal(sigma.rho, tol...)
}

// applyChannelFunc is a helper function that applies a quantum channel to the specified qubits.
// If no qubits are specified, the channel is applied to all qubits in the density matrix.
func (m *DensityMatrix) applyChannelFunc(f func(int) channel.ChannelFunc, qb ...int) *DensityMatrix {
	if len(qb) == 0 {
		qb = make([]int, m.NumQubits())
		for i := range qb {
			qb[i] = i
		}
	}

	fn := make([]channel.ChannelFunc, len(qb))
	for i, q := range qb {
		fn[i] = f(q)
	}

	return m.ApplyChannelFunc(fn...)
}

// Sqrt returns the positive square root of the density matrix.
// Optional absolute and relative tolerances control Jacobi rotations.
// A single value sets both tolerances. By default rotations continue
// to the relative precision of the column inner products.
func (m *DensityMatrix) Sqrt(tol ...float64) (*DensityMatrix, error) {
	x, s, _, err := svd.Jacobi(m.factor, svd.WithTolerances(tol...))
	if err != nil {
		return nil, err
	}

	// If X = U S V†, the square root of X X† is U S U†.
	for _, row := range x.Seq2() {
		for j := range row {
			row[j] *= complex(math.Sqrt(s[j]), 0)
		}
	}

	return &DensityMatrix{
		rho:    x.MatMul(x.Dagger()),
		factor: x,
	}, nil
}

// split separates the bits of x into two integers according to mask.
//
// Bits where mask has value 1 are extracted into the returned trace value,
// preserving their relative order. Bits where mask has value 0 are extracted
// into the returned kept value.
//
// The n parameter specifies the number of bits of x to consider.
//
// For example:
//
//	n = 3
//	x = 0b101
//	mask = 0b010
//
// The bit at position 1 is traced out, so:
//
//	trace = 0b0
//	kept  = 0b11
//
// This helper is used when computing partial traces of density matrices.
func split(x, n, mask int) (int, int) {
	var trace, kept, trPos, kpPos int
	for i := range n {
		bit := (x >> i) & 1

		if (mask>>i)&1 == 1 {
			trace |= bit << trPos
			trPos++
			continue
		}

		kept |= bit << kpPos
		kpPos++
	}

	return trace, kept
}

// Each column of x is a state scaled by the square root of its probability.
// Compress wide ensembles so repeated channels do not multiply storage.
func compact(x *matrix.Matrix) *matrix.Matrix {
	if x.Cols <= x.Rows {
		return x
	}

	u, s, _, err := svd.Jacobi(x)
	if err != nil {
		// Keep the original ensemble if rotations fail.
		return x
	}

	for _, row := range u.Seq2() {
		for j := range row {
			row[j] *= complex(s[j], 0)
		}
	}

	return u
}

func squaredNorm(v []complex128) float64 {
	var sum float64
	for _, z := range v {
		sum += real(z)*real(z) + imag(z)*imag(z)
	}

	return sum
}
