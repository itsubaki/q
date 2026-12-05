package function

import "github.com/itsubaki/q"

func CAdd(qsim *q.Q, control q.Qubit, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	CMAJ(qsim, control, a[n-1], b[n-1], carry)
	for i := n - 2; i >= 0; i-- {
		CMAJ(qsim, control, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		CUMA(qsim, control, a[i], b[i], a[i+1])
	}

	CUMA(qsim, control, a[n-1], b[n-1], carry)
}

func InvCAdd(qsim *q.Q, control q.Qubit, a, b []q.Qubit, carry q.Qubit) {
	if len(a) == 0 {
		return
	}

	n := len(a)
	InvCUMA(qsim, control, a[n-1], b[n-1], carry)
	for i := n - 2; i >= 0; i-- {
		InvCUMA(qsim, control, a[i], b[i], a[i+1])
	}

	for i := range n - 1 {
		InvCMAJ(qsim, control, a[i], b[i], a[i+1])
	}

	InvCMAJ(qsim, control, a[n-1], b[n-1], carry)
}

func CMAJ(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCNOT(control, a, b)
	qsim.CCNOT(control, a, carry)
	qsim.CCCNOT(control, carry, b, a)
}

func InvCMAJ(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCCNOT(control, carry, b, a)
	qsim.CCNOT(control, a, carry)
	qsim.CCNOT(control, a, b)
}

func CUMA(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCCNOT(control, carry, b, a)
	qsim.CCNOT(control, a, carry)
	qsim.CCNOT(control, carry, b)
}

func InvCUMA(qsim *q.Q, control, a, b, carry q.Qubit) {
	qsim.CCNOT(control, carry, b)
	qsim.CCNOT(control, a, carry)
	qsim.CCCNOT(control, carry, b, a)
}
