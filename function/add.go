package function

import (
	"slices"

	"github.com/itsubaki/q"
)

// MAJ applies the majority stage of a ripple-carry adder.
// On basis inputs (a, b, carry), it writes the majority bit to a, a XOR b to b,
// and a XOR carry to carry, using the original input values.
//
// qsim must be non-nil. The three qubits must have distinct indices in
// [0, qsim.NumQubits()). Each input bit may be 0 or 1; no zero initialization
// is required. Superpositions of these inputs are supported.
func MAJ(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CNOT(a, b)
	qsim.CNOT(a, carry)
	qsim.CCNOT(carry, b, a)
}

// InvMAJ applies the inverse of MAJ.
//
// qsim must be non-nil. The qubits a, b, and carry must have distinct indices
// in [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func InvMAJ(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CCNOT(carry, b, a)
	qsim.CNOT(a, carry)
	qsim.CNOT(a, b)
}

// UMA applies the unmajority-and-add stage of a ripple-carry adder.
// In an adder, it restores the inputs used to propagate the carry and leaves
// the sum bit in b. UMA is not the inverse of MAJ; applying MAJ then UMA maps
// (a, b, carry) to (a, a XOR b XOR carry, carry).
//
// qsim must be non-nil. The three qubits must have distinct indices in
// [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func UMA(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CCNOT(carry, b, a)
	qsim.CNOT(a, carry)
	qsim.CNOT(carry, b)
}

// InvUMA applies the inverse of UMA.
//
// qsim must be non-nil. The qubits a, b, and carry must have distinct indices
// in [0, qsim.NumQubits()). Each input bit may be 0 or 1, including in
// superposition; no zero initialization is required.
func InvUMA(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CNOT(carry, b)
	qsim.CNOT(a, carry)
	qsim.CCNOT(carry, b, a)
}

// Add replaces b with (a+b+carry) mod 2^n, preserving a and carry.
// Initialize carry to |0> to compute a+b without an incoming carry.
// Overflow is discarded; carry is not an output overflow flag.
//
// qsim must be non-nil. Registers a and b must have the same length n and be
// ordered most significant bit first. Their integer values may independently
// range over [0, 2^n); carry may be 0 or 1. Superpositions are supported.
// All qubits in a, b, and carry must have distinct indices in
// [0, qsim.NumQubits()). Empty registers are a no-op.
//
// No qubits are allocated. The caller supplies carry, which returns to its
// input value (in particular, |0> if initialized to |0>).
func Add(qsim *q.Q, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	MAJ(qsim, a[n-1], b[n-1], carry)
	for i := range slices.Backward(a[:n-1]) {
		MAJ(qsim, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		UMA(qsim, a[i], b[i], a[i+1])
	}

	UMA(qsim, a[n-1], b[n-1], carry)
}

// InvAdd replaces b with (b-a-carry) mod 2^n, reversing Add.
// It preserves a and carry. Initialize carry to |0> to compute b-a.
// Underflow wraps modulo 2^n; carry is not an output borrow flag.
//
// qsim must be non-nil. Registers a and b must have the same length n and be
// ordered most significant bit first. Their integer values may independently
// range over [0, 2^n); carry may be 0 or 1. Superpositions are supported.
// All qubits in a, b, and carry must have distinct indices in
// [0, qsim.NumQubits()). Empty registers are a no-op.
//
// No qubits are allocated. The caller supplies carry, which returns to its
// input value (in particular, |0> if initialized to |0>).
func InvAdd(qsim *q.Q, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	InvUMA(qsim, a[n-1], b[n-1], carry)
	for i := range slices.Backward(a[:n-1]) {
		InvUMA(qsim, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		InvMAJ(qsim, a[i], b[i], a[i+1])
	}

	InvMAJ(qsim, a[n-1], b[n-1], carry)
}
