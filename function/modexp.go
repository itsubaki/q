package function

import (
	"fmt"
	"slices"

	"github.com/itsubaki/q"
	"github.com/itsubaki/q/math/number"
)

var ErrNotCoprime = fmt.Errorf("a and N must be coprime")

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

func CModAdd(qsim *q.Q, a, N int, control q.Qubit, target, work []q.Qubit, carry, flag q.Qubit) {
	xorConst := func(qsim *q.Q, value int, target []q.Qubit) {
		for i := range target {
			if value&(1<<(len(target)-1-i)) != 0 {
				qsim.X(target[i])
			}
		}
	}

	xorConst(qsim, a, work)
	CAdd(qsim, control, work, target, carry)

	// Subtract N and restore it if the result is negative.
	xorConst(qsim, a^N, work)
	InvCAdd(qsim, control, work, target, carry)
	qsim.CCNOT(control, target[0], flag)
	CAdd(qsim, flag, work, target, carry)

	// Temporarily subtract a to recover the reduction decision and clear flag.
	xorConst(qsim, N^a, work)
	InvCAdd(qsim, control, work, target, carry)
	qsim.X(target[0])
	qsim.CCNOT(control, target[0], flag)
	qsim.X(target[0])
	CAdd(qsim, control, work, target, carry)
	xorConst(qsim, a, work)
}

func CModMulAdd(qsim *q.Q, a, N int, control q.Qubit, source, target, work []q.Qubit, carry, flag, enable q.Qubit) {
	coefficient := a
	for _, bit := range slices.Backward(source) {
		qsim.CCNOT(control, bit, enable)
		CModAdd(qsim, coefficient, N, enable, target, work, carry, flag)
		qsim.CCNOT(control, bit, enable)
		coefficient = (2 * coefficient) % N
	}
}

func InvCModMulAdd(qsim *q.Q, a, N int, control q.Qubit, source, target, work []q.Qubit, carry, flag, enable q.Qubit) {
	CModMulAdd(qsim, (N-a)%N, N, control, source, target, work, carry, flag, enable)
}

func CModMul(qsim *q.Q, a, N int, control q.Qubit, target, product, work []q.Qubit, carry, flag, enable q.Qubit) error {
	inv, ok := number.ModInverse(a, N)
	if !ok {
		return ErrNotCoprime
	}

	if a == 1 {
		return nil
	}

	CModMulAdd(qsim, a, N, control, target, product, work, carry, flag, enable)
	for i := range target {
		Fredkin(qsim, control, target[i], product[i+1])
	}

	InvCModMulAdd(qsim, inv, N, control, target, product, work, carry, flag, enable)
	return nil
}

func CModExp2(qsim *q.Q, a, j, N int, control q.Qubit, target, product, work []q.Qubit, carry, flag, enable q.Qubit) error {
	return CModMul(qsim, number.ModExp2(a, j, N), N, control, target, product, work, carry, flag, enable)
}
