package function

import "github.com/itsubaki/q"

func MAJ(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CNOT(a, b)
	qsim.CNOT(a, c)
	qsim.CCNOT(c, b, a)
}

func UMA(qsim *q.Q, a, b, c q.Qubit) {
	qsim.CCNOT(c, b, a)
	qsim.CNOT(a, c)
	qsim.CNOT(c, b)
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
