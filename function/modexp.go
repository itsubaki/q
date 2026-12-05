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
