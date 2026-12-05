package function

import "github.com/itsubaki/q"

func MAJ(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CNOT(a, b)
	qsim.CNOT(a, c)
	qsim.CCNOT(c, b, a)
}

func InvMAJ(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CCNOT(c, b, a)
	qsim.CNOT(a, c)
	qsim.CNOT(a, b)
}

func UMA(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CCNOT(c, b, a)
	qsim.CNOT(a, c)
	qsim.CNOT(c, b)
}

func InvUMA(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CNOT(c, b)
	qsim.CNOT(a, c)
	qsim.CCNOT(c, b, a)
}

func Add(qsim *q.Q, a, b []q.Qubit, c q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	MAJ(qsim, a[n-1], b[n-1], c)
	for i := n - 2; i >= 0; i-- {
		MAJ(qsim, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		UMA(qsim, a[i], b[i], a[i+1])
	}

	UMA(qsim, a[n-1], b[n-1], c)
}

func InvAdd(qsim *q.Q, a, b []q.Qubit, c q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	InvUMA(qsim, a[n-1], b[n-1], c)
	for i := n - 2; i >= 0; i-- {
		InvUMA(qsim, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		InvMAJ(qsim, a[i], b[i], a[i+1])
	}

	InvMAJ(qsim, a[n-1], b[n-1], c)
}
