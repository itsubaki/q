package function

import (
	"fmt"
	"slices"

	"github.com/itsubaki/q"
	"github.com/itsubaki/q/math/number"
)

// ErrNotCoprime indicates that the modular multiplier has no inverse modulo N.
var ErrNotCoprime = fmt.Errorf("a and N must be coprime")

// CMAJ applies MAJ to a, b, and carry when control is 1.
// When control is 0, all inputs are unchanged. The control bit is preserved.
//
// qsim must be non-nil. All four qubits must have distinct indices in
// [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func CMAJ(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCNOT(control, a, b)
	qsim.CCNOT(control, a, carry)
	qsim.CCCNOT(control, carry, b, a)
}

// InvCMAJ reverses CMAJ, applying InvMAJ when control is 1.
// When control is 0, all inputs are unchanged. The control bit is preserved.
//
// qsim must be non-nil. The qubits control, a, b, and carry must have distinct
// indices in [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func InvCMAJ(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCCNOT(control, carry, b, a)
	qsim.CCNOT(control, a, carry)
	qsim.CCNOT(control, a, b)
}

// CUMA applies UMA to a, b, and carry when control is 1.
// When control is 0, all inputs are unchanged. The control bit is preserved.
//
// qsim must be non-nil. All four qubits must have distinct indices in
// [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func CUMA(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCCNOT(control, carry, b, a)
	qsim.CCNOT(control, a, carry)
	qsim.CCNOT(control, carry, b)
}

// InvCUMA reverses CUMA, applying InvUMA when control is 1.
// When control is 0, all inputs are unchanged. The control bit is preserved.
//
// qsim must be non-nil. The qubits control, a, b, and carry must have distinct
// indices in [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func InvCUMA(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCNOT(control, carry, b)
	qsim.CCNOT(control, a, carry)
	qsim.CCCNOT(control, carry, b, a)
}

// CAdd applies Add when control is 1: b becomes (a+b+carry) mod 2^n.
// When control is 0, all inputs are unchanged. It preserves control, a, and
// carry. Initialize carry to |0> for a+b. Overflow is discarded, rather than
// written to carry.
//
// qsim must be non-nil. Registers a and b must have the same length n and be
// ordered most significant bit first. Their integer values may independently
// range over [0, 2^n); control and carry may each be 0 or 1. Superpositions
// are supported. All qubits must have distinct indices in
// [0, qsim.NumQubits()). Empty registers are a no-op.
//
// No qubits are allocated. The caller supplies carry, which returns to its
// input value (in particular, |0> if initialized to |0>).
func CAdd(qsim *q.Q, control q.Qubit, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	CMAJ(qsim, control, a[n-1], b[n-1], carry)
	for i := range slices.Backward(a[:n-1]) {
		CMAJ(qsim, control, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		CUMA(qsim, control, a[i], b[i], a[i+1])
	}

	CUMA(qsim, control, a[n-1], b[n-1], carry)
}

// InvCAdd reverses CAdd: when control is 1, b becomes (b-a-carry) mod 2^n.
// When control is 0, all inputs are unchanged. It preserves control, a, and
// carry. Initialize carry to |0> for b-a. Underflow wraps modulo 2^n;
// carry is not an output borrow flag.
//
// qsim must be non-nil. Registers a and b must have the same length n and be
// ordered most significant bit first. Their integer values may independently
// range over [0, 2^n); control and carry may each be 0 or 1. Superpositions
// are supported. All qubits must have distinct indices in
// [0, qsim.NumQubits()). Empty registers are a no-op.
//
// No qubits are allocated. The caller supplies carry, which returns to its
// input value (in particular, |0> if initialized to |0>).
func InvCAdd(qsim *q.Q, control q.Qubit, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	InvCUMA(qsim, control, a[n-1], b[n-1], carry)
	for i := range slices.Backward(a[:n-1]) {
		InvCUMA(qsim, control, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		InvCMAJ(qsim, control, a[i], b[i], a[i+1])
	}

	InvCMAJ(qsim, control, a[n-1], b[n-1], carry)
}

// CModAdd replaces target with (target+a) mod N when control is 1.
// When control is 0, target is unchanged. The control bit is preserved.
//
// The caller must satisfy these preconditions:
//   - qsim is non-nil; N > 0 and 0 <= a < N.
//   - target represents an integer x with 0 <= x < N.
//   - target and work have equal length m, with m >= bits.Len(uint(N))+1,
//     and are ordered most significant bit first. The leading target bit
//     starts at zero and is used to detect underflow.
//   - work, carry, and underflow start in the all-zero state.
//   - All qubits have distinct indices in [0, qsim.NumQubits()).
//
// control may be 0 or 1, including in superposition. Superpositions of valid
// target values are supported. The result is in [0, N), the leading target
// bit returns to zero, and work, carry, and underflow return to zero. carry is used
// for addition; underflow temporarily records whether subtracting N underflows.
// All workspace is supplied by the caller; no qubits are allocated.
//
// The modular arithmetic and workspace guarantees apply only to this valid
// input subspace. The preconditions are not checked at runtime.
func CModAdd(qsim *q.Q, a, N int, control q.Qubit, target, work []q.Qubit, carry, underflow q.Qubit) {
	// xor flips the target bits selected by the classical constant value.
	// For 0 <= value < 2^len(target), it maps target to target XOR value.
	xor := func(qsim *q.Q, value int, target []q.Qubit) {
		for i := range target {
			if value&(1<<(len(target)-1-i)) != 0 {
				qsim.X(target[i])
			}
		}
	}

	xor(qsim, a, work)
	CAdd(qsim, control, work, target, carry)

	// Subtract N and restore it if the result is negative.
	xor(qsim, a^N, work)
	InvCAdd(qsim, control, work, target, carry)
	qsim.CCNOT(control, target[0], underflow)
	CAdd(qsim, underflow, work, target, carry)

	// Temporarily subtract a to recover the reduction decision and clear underflow.
	xor(qsim, N^a, work)
	InvCAdd(qsim, control, work, target, carry)
	qsim.X(target[0])
	qsim.CCNOT(control, target[0], underflow)
	qsim.X(target[0])
	CAdd(qsim, control, work, target, carry)
	xor(qsim, a, work)
}

// CModMulAdd replaces target with (target+a*source) mod N when control is 1.
// When control is 0, target is unchanged. It preserves source and control.
//
// The caller must satisfy these preconditions:
//   - qsim is non-nil; N > 0 and 0 <= a < N.
//   - source represents x in [0, 2^len(source)); target represents y in [0, N).
//   - target and work have equal length m, with m >= bits.Len(uint(N))+1.
//     All registers are ordered most significant bit first.
//   - work, carry, underflow, and mulControl start in the all-zero state.
//   - All qubits have distinct indices in [0, qsim.NumQubits()).
//   - 2*(N-1) fits in int, so doubling a modular coefficient cannot overflow.
//
// control may be 0 or 1, including in superposition. Superpositions of valid
// source and target values are supported. The result is in [0, N), and work,
// carry, underflow, and mulControl return to zero. mulControl temporarily holds control
// AND the current source bit; carry and underflow are used by CModAdd.
// All workspace is supplied by the caller; no qubits are allocated.
//
// The modular arithmetic and workspace guarantees apply only to this valid
// input subspace. The preconditions are not checked at runtime.
func CModMulAdd(qsim *q.Q, a, N int, control q.Qubit, source, target, work []q.Qubit, carry, underflow, mulControl q.Qubit) {
	coefficient := a
	for _, bit := range slices.Backward(source) {
		qsim.CCNOT(control, bit, mulControl)
		CModAdd(qsim, coefficient, N, mulControl, target, work, carry, underflow)
		qsim.CCNOT(control, bit, mulControl)
		coefficient = (2 * coefficient) % N
	}
}

// InvCModMulAdd reverses CModMulAdd on its valid input subspace.
// When control is 1, target becomes (target-a*source) mod N; when control is
// 0, target is unchanged. It preserves source and control.
//
// The caller must satisfy these preconditions:
//   - qsim is non-nil; N > 0 and 0 <= a < N.
//   - source represents x in [0, 2^len(source)); target represents y in [0, N).
//   - target and work have equal length m, with m >= bits.Len(uint(N))+1.
//     All registers are ordered most significant bit first.
//   - work, carry, underflow, and mulControl start in the all-zero state.
//   - All qubits have distinct indices in [0, qsim.NumQubits()).
//   - 2*(N-1) fits in int, so doubling a modular coefficient cannot overflow.
//
// control may be 0 or 1, including in superposition. Superpositions of valid
// source and target values are supported. The result is in [0, N), and work,
// carry, underflow, and mulControl return to zero. Workspace roles are as in CModMulAdd.
// All workspace is supplied by the caller; no qubits are allocated.
// No modular arithmetic or workspace guarantee is made outside the stated
// input subspace. The preconditions are not checked at runtime.
func InvCModMulAdd(qsim *q.Q, a, N int, control q.Qubit, source, target, work []q.Qubit, carry, underflow, mulControl q.Qubit) {
	CModMulAdd(qsim, (N-a)%N, N, control, source, target, work, carry, underflow, mulControl)
}

// CModMul replaces target with a*target mod N when control is 1.
// When control is 0, target is unchanged. The control bit is preserved.
//
// The caller must satisfy these preconditions:
//   - qsim is non-nil; N > 1, 0 < a < N, and gcd(a, N) = 1.
//   - target represents an integer x with 0 <= x < N.
//   - target has length n >= bits.Len(uint(N)); product and work each have
//     length n+1. All registers are ordered most significant bit first.
//   - product, work, carry, underflow, and mulControl start in the all-zero state.
//   - All qubits have distinct indices in [0, qsim.NumQubits()).
//   - 2*(N-1) fits in int, as required by CModMulAdd.
//
// control may be 0 or 1, including in superposition. Superpositions of valid
// target values are supported. The result is in [0, N). product temporarily
// holds the multiplication result; work, carry, underflow, and mulControl are used by
// CModMulAdd. All workspace returns to zero and is supplied by the caller;
// no qubits are allocated.
//
// CModMul returns ErrNotCoprime without applying gates if a has no inverse
// modulo N. Other preconditions are not checked. The modular arithmetic and
// workspace guarantees apply only to the stated input subspace.
func CModMul(qsim *q.Q, a, N int, control q.Qubit, target, product, work []q.Qubit, carry, underflow, mulControl q.Qubit) error {
	inv, ok := number.ModInverse(a, N)
	if !ok {
		return ErrNotCoprime
	}

	if a == 1 {
		return nil
	}

	CModMulAdd(qsim, a, N, control, target, product, work, carry, underflow, mulControl)
	for i := range target {
		Fredkin(qsim, control, target[i], product[i+1])
	}

	InvCModMulAdd(qsim, inv, N, control, target, product, work, carry, underflow, mulControl)
	return nil
}

// CModExp2 replaces target with a^(2^j)*target mod N when control is 1.
// When control is 0, target is unchanged. The control bit is preserved.
// The multiplier a^(2^j) mod N is computed classically before applying CModMul.
//
// The caller must satisfy these preconditions:
//   - qsim is non-nil; j >= 0, N > 1, 0 < a < N, and gcd(a, N) = 1.
//   - target represents an integer x with 0 <= x < N.
//   - target has length n >= bits.Len(uint(N)); product and work each have
//     length n+1. All registers are ordered most significant bit first.
//   - product, work, carry, underflow, and mulControl start in the all-zero state.
//   - All qubits have distinct indices in [0, qsim.NumQubits()).
//   - The intermediate products in number.ModExp2 and the coefficient
//     doubling in CModMulAdd fit in int.
//
// control may be 0 or 1, including in superposition. Superpositions of valid
// target values are supported. The result is in [0, N); all workspace returns
// to zero and may be reused by subsequent calls. Workspace roles are as in
// CModMul. All workspace is supplied by the caller; no qubits are allocated.
//
// CModExp2 propagates ErrNotCoprime from CModMul if the computed multiplier
// has no inverse modulo N. Other preconditions are not checked. The modular
// arithmetic and workspace guarantees apply only to the stated input subspace.
// In Shor's algorithm, initializing target to 1 and choosing a coprime to N
// keeps target in this subspace throughout modular exponentiation.
func CModExp2(qsim *q.Q, a, j, N int, control q.Qubit, target, product, work []q.Qubit, carry, underflow, mulControl q.Qubit) error {
	return CModMul(qsim, number.ModExp2(a, j, N), N, control, target, product, work, carry, underflow, mulControl)
}
