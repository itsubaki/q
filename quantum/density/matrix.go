package density

import (
	"iter"
	"math"
	"math/bits"
	"math/cmplx"

	"github.com/itsubaki/q/math/eigen"
	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/quantum/channel"
	"github.com/itsubaki/q/quantum/qubit"
)

// DensityMatrix represents a quantum state in the density matrix formalism.
type DensityMatrix struct {
	rho *matrix.Matrix
}

// New returns a density matrix constructed from a pure state represented by a qubit.
func New(qb *qubit.Qubit) *DensityMatrix {
	return NewMixed([]WeightedState{
		{
			Probability: 1.0,
			Qubit:       qb,
		},
	})
}

// NewMixed returns a density matrix constructed from a set of states.
func NewMixed(states []WeightedState) *DensityMatrix {
	if len(states) == 0 {
		return &DensityMatrix{
			rho: matrix.New(),
		}
	}

	n := states[0].Qubit.Dim()
	rho := matrix.Zero(n, n)
	for _, s := range Normalize(states) {
		op := s.OuterProduct().Mul(complex(s.Probability, 0))
		rho = rho.Add(op)
	}

	return &DensityMatrix{
		rho: rho,
	}
}

// At returns the value at (i, j).
func (m *DensityMatrix) At(i, j int) complex128 {
	return m.rho.At(i, j)
}

// Seq2 returns a sequence of rows.
func (m *DensityMatrix) Seq2() iter.Seq2[int, []complex128] {
	return m.rho.Seq2()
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
	_, d, err := eigen.Jacobi(m.rho.Sub(sigma.rho), 100)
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
	// The eigenvalues of [0 A; A† 0] are the singular values of A in
	// positive and negative pairs. This avoids squaring small singular values.
	sqrtm, err := m.Sqrt(0)
	if err != nil {
		return 0, err
	}

	sqrts, err := sigma.Sqrt(0)
	if err != nil {
		return 0, err
	}

	a := matrix.MatMul(sqrtm.rho, sqrts.rho)
	n := a.Rows
	h := matrix.Zero(2*n, 2*n)
	for i := range n {
		for j := range n {
			z := a.At(i, j)
			h.Set(i, n+j, z)
			h.Set(n+j, i, cmplx.Conj(z))
		}
	}

	_, d, err := eigen.Jacobi(h, 100)
	if err != nil {
		return 0, err
	}

	var tr float64
	for i := range d.Rows {
		tr += math.Abs(real(d.At(i, i)))
	}

	return 0.5 * tr, nil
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
	// Diagonalize even small off-diagonal components before taking logarithms.
	_, d, err := spectrum(m.rho, 0)
	if err != nil {
		return 0, err
	}

	var entropy float64
	for i := range d.Rows {
		if lambda := real(d.At(i, i)); lambda > 0 {
			entropy -= lambda * math.Log2(lambda)
		}
	}

	return max(0, entropy), nil
}

// RelativeEntropy returns the quantum relative entropy.
// If supp(m) is not contained in supp(sigma), it returns +Inf.
//
// Support is estimated numerically. For each computed null eigenvector of
// sigma, weights in m up to (2*n*epsilon.MachineEpsilon)^2 are treated as
// zero, where n is the matrix dimension. This heuristic can miss tiny
// weights or report +Inf for nearly singular states due to roundoff.
func (m *DensityMatrix) RelativeEntropy(sigma *DensityMatrix) (float64, error) {
	// Diagonalize even small off-diagonal components before computing log(sigma).
	v, d, err := spectrum(sigma.rho, 0)
	if err != nil {
		return 0, err
	}

	// Allow a factor of two for eigenvector roundoff, then square for probability.
	eps := 2 * float64(d.Rows) * epsilon.MachineEpsilon
	for i := range d.Rows {
		lambda := real(d.At(i, i))
		if lambda > 0 {
			d.Set(i, i, complex(math.Log2(lambda), 0))
			continue
		}

		if overlap(m.rho, v, i) <= eps*eps {
			d.Set(i, i, 0)
			continue
		}

		return math.Inf(1), nil
	}

	logsig := matrix.MatMul(v, d, v.Dagger())
	a, err := m.VonNeumannEntropy()
	if err != nil {
		return 0, err
	}

	b := matrix.MatMul(m.rho, logsig)
	entropy := -a - real(b.Trace())
	return max(0, entropy), nil
}

// Sqrt returns the square root of the density matrix.
func (m *DensityMatrix) Sqrt(tol ...float64) (*DensityMatrix, error) {
	v, d, err := sqrt(m.rho, tol...)
	if err != nil {
		return nil, err
	}

	return &DensityMatrix{
		rho: matrix.MatMul(v, d, v.Dagger()),
	}, nil
}

// TensorProduct returns the tensor product of two density matrices.
func (m *DensityMatrix) TensorProduct(n *DensityMatrix) *DensityMatrix {
	return &DensityMatrix{
		rho: m.rho.TensorProduct(n.rho),
	}
}

// Clone returns a copy of m.
func (m *DensityMatrix) Clone() *DensityMatrix {
	return &DensityMatrix{
		rho: m.rho.Clone(),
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
// Computing the matrix square root can also treat tiny positive eigenvalues
// as zero, causing Measure to return zero for an outcome with positive probability.
func (m *DensityMatrix) Measure(projector *matrix.Matrix) (float64, *DensityMatrix, error) {
	// Form P rho P as A A† to preserve Hermiticity even for rare outcomes.
	sqrtm, err := m.Sqrt(0)
	if err != nil {
		return 0, nil, err
	}

	// Reproject to remove components outside the range of P left by
	// cancellation in P sqrt(rho). In exact arithmetic P² = P.
	a := projector.MatMul(sqrtm.rho)
	a = projector.MatMul(a)

	// Scale before squaring so that subnormal probabilities do not
	// destroy the relative weights of the post-measurement state.
	var scale float64
	for _, z := range a.Data {
		scale = max(scale, math.Abs(real(z)), math.Abs(imag(z)))
	}

	// All projected amplitudes are zero, so there is nothing to normalize.
	if scale == 0 {
		return 0, &DensityMatrix{
			rho: matrix.ZeroLike(m.rho),
		}, nil
	}

	for i, z := range a.Data {
		a.Data[i] = complex(real(z)/scale, imag(z)/scale)
	}

	rho := matrix.MatMul(a, a.Dagger())
	tr := real(rho.Trace())
	p := tr * scale * scale
	// Restoring the original scale can underflow the probability to zero.
	if p == 0 {
		return 0, &DensityMatrix{
			rho: matrix.ZeroLike(m.rho),
		}, nil
	}

	for i, z := range rho.Data {
		rho.Data[i] = complex(real(z)/tr, imag(z)/tr)
	}

	return min(1, p), &DensityMatrix{
		rho: rho,
	}, nil
}

// PartialTrace returns the density matrix obtained by tracing out the specified qubits.
// Indices must be in [0, n), where n is the number of qubits in the matrix.
// Duplicate indices are ignored. Tracing out all qubits returns a 1x1 matrix
// containing the trace of the original matrix.
func (m *DensityMatrix) PartialTrace(qb ...int) *DensityMatrix {
	n := m.NumQubits()

	// mask for the qubits to be traced out
	var mask int
	for _, q := range qb {
		mask |= 1 << (n - 1 - q)
	}

	p, q := m.Dim()
	d := 1 << (n - bits.OnesCount(uint(mask)))
	rho := matrix.Zero(d, d)
	for i := range p {
		ti, ki := split(i, n, mask)
		for j := range q {
			tj, kj := split(j, n, mask)
			if ti != tj {
				continue
			}

			rho.AddAt(ki, kj, m.At(i, j))
		}
	}

	return &DensityMatrix{
		rho: rho,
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
	for _, k := range ops {
		rho = rho.Add(matrix.MatMul(k, m.rho, k.Dagger()))
	}

	return &DensityMatrix{
		rho: rho,
	}
}

// Equal returns true if the density matrices are equal.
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

// sqrt returns v and diagonal d such that sqrt(a) = v * d * v†.
func sqrt(a *matrix.Matrix, tol ...float64) (*matrix.Matrix, *matrix.Matrix, error) {
	// A root of size atol corresponds to an eigenvalue of size atol².
	atol, rtol := epsilon.Tol(tol...)
	v, d, err := spectrum(a, 0, min(epsilon.MachineEpsilon, atol*atol, rtol))
	if err != nil {
		return nil, nil, err
	}

	d.Fdiag(func(lambda complex128) complex128 {
		return complex(math.Sqrt(real(lambda)), 0)
	})

	return v, d, nil
}

// spectrum diagonalizes a positive semidefinite matrix. Check eigenvalues
// near the numerical noise floor for cancellation before taking logs or roots.
func spectrum(a *matrix.Matrix, tol ...float64) (*matrix.Matrix, *matrix.Matrix, error) {
	v, d, err := eigen.Jacobi(a, 100, tol...)
	if err != nil {
		return nil, nil, err
	}

	for i := range d.Rows {
		if real(d.At(i, i)) <= float64(d.Rows)*epsilon.MachineEpsilon {
			d.Set(i, i, complex(overlap(a, v, i), 0))
		}
	}

	return v, d, nil
}

// overlap computes v† rho v for column idx. Scale the roundoff threshold
// by the terms in the sum so a tiny weight without cancellation survives.
func overlap(rho, vectors *matrix.Matrix, idx int) float64 {
	var sum, scale float64
	for i := range rho.Rows {
		vi := cmplx.Conj(vectors.At(i, idx))
		for j := range rho.Cols {
			term := vi * rho.At(i, j) * vectors.At(j, idx)
			sum += real(term)
			scale += cmplx.Abs(term)
		}
	}

	if sum <= float64(rho.Rows)*epsilon.MachineEpsilon*scale {
		return 0
	}

	return sum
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
