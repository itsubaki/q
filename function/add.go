package function

import (
	"slices"

	"github.com/itsubaki/q"
)

func MAJ(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CNOT(a, b)
	qsim.CNOT(a, carry)
	qsim.CCNOT(carry, b, a)
}

func InvMAJ(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CCNOT(carry, b, a)
	qsim.CNOT(a, carry)
	qsim.CNOT(a, b)
}

func UMA(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CCNOT(carry, b, a)
	qsim.CNOT(a, carry)
	qsim.CNOT(carry, b)
}

func InvUMA(qsim *q.Q, a, b, carry q.Qubit) {
	qsim.CNOT(carry, b)
	qsim.CNOT(a, carry)
	qsim.CCNOT(carry, b, a)
}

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
