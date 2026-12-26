package main

import (
	"flag"
	"fmt"
	"math/bits"
	"slices"
	"strings"

	"github.com/itsubaki/q"
	F "github.com/itsubaki/q/function"
	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/math/rand"
	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/qubit"
)

type CModExp2Func func(qsim *q.Q, a, j, N int, control q.Qubit, target []q.Qubit, product, work []q.Qubit, carry, underflow, mulControl q.Qubit) error

// go run main.go --N 15
// go run main.go --N 15 -explicit
func main() {
	var N, t, a int
	var seed uint64
	var explicit bool
	flag.IntVar(&N, "N", 15, "positive integer")
	flag.IntVar(&t, "t", 3, "positive number of precision bits")
	flag.IntVar(&a, "a", -1, "coprime number of N")
	flag.Uint64Var(&seed, "seed", 0, "PRNG seed for measurements")
	flag.BoolVar(&explicit, "explicit", false, "use an explicit quantum circuit for modular exponentiation")
	flag.Parse()

	// validate inputs
	if t < 1 {
		fmt.Printf("t=%d. t must be greater than 0.\n", t)
		return
	}

	if N < 2 {
		fmt.Printf("N=%d. N must be greater than 1.\n", N)
		return
	}

	// prime number test
	if number.IsEven(N) {
		fmt.Printf("N=%d is even. p=%d, q=%d.\n", N, 2, N/2)
		return
	}

	if a, b, ok := number.BaseExp(N); ok {
		fmt.Printf("N=%d. N is exponentiation. %d^%d.\n", N, a, b)
		return
	}

	if number.IsPrime(N) {
		fmt.Printf("N=%d is prime.\n", N)
		return
	}

	// choose a coprime number of N
	if a < 0 {
		a = rand.Coprime(N)
	}

	if a < 2 || a > N-1 {
		fmt.Printf("N=%d, a=%d. a must be 1 < a < N.\n", N, a)
		return
	}

	if gcd := number.GCD(N, a); gcd != 1 {
		fmt.Printf("N=%d, a=%d. N and a are not coprime. gcd(N, a)=%d.\n", N, a, gcd)
		return
	}

	fmt.Printf("N=%d, a=%d, t=%d, seed=%d.\n\n", N, a, t, seed)

	// quantum simulator
	qsim := q.New()
	if seed > 0 {
		qsim.SetRand(rand.Const(seed))
	}

	// initialize
	r0 := qsim.Zeros(t)
	r1 := qsim.Zeros(bits.Len(uint(N)))
	var cmodexp2 CModExp2Func = func(qsim *q.Q, a, j, N int, control q.Qubit, target []q.Qubit, _, _ []q.Qubit, _, _, _ q.Qubit) error {
		CModExp2(qsim, a, j, N, control, target)
		return nil
	}

	// workspace for controlled modular exponentiation
	var product, work []q.Qubit
	var carry, underflow, mulControl q.Qubit
	if explicit {
		cmodexp2 = F.CModExp2
		product = qsim.Zeros(len(r1) + 1)
		work = qsim.Zeros(len(r1) + 1)
		carry = qsim.Zero()
		underflow = qsim.Zero()
		mulControl = qsim.Zero()
	}

	qsim.X(r1[len(r1)-1])
	print("initial state", qsim, r0, r1)

	qsim.H(r0...)
	print("create superposition", qsim, r0, r1)

	// controlled modular exponentiation
	for j := range r0 {
		if err := cmodexp2(qsim, a, j, N, r0[j], r1, product, work, carry, underflow, mulControl); err != nil {
			fmt.Printf("error applying controlled-U[%d]: %v\n", j, err)
			return
		}

		print(fmt.Sprintf("apply controlled-U[%d]", j), qsim, r0, r1)
	}

	// inverse QFT
	F.InvQFT(qsim, r0...)
	print("apply inverse QFT", qsim, r0, r1)

	// measurement
	qsim.Measure(r1...)
	print("measure reg1", qsim, r0, r1)

	// classical post-processing
	var prob float64
	for _, state := range q.Trunc(qsim.State(r0)) {
		m := state.BinaryString()[0] // m is the binary string representation of r0
		k := number.MustParseInt(m)  // k is the integer representation of m
		phi := number.Ldexp(k, -t)   // phi is the estimated phase, which is k / 2^t
		p := state.Probability() * 100

		s, r, d, ok := number.FindOrder(a, N, phi)
		if !ok || number.IsOdd(r) {
			fmt.Printf("  k=%4d: N=%d, a=%d, t=%d; s/r=%4d/%4d ([0.%v]~%.4f); prob=%5.2f%%;\n", k, N, a, t, s, r, m, d, p)
			continue
		}

		// Reduce a^(r/2) modulo N to avoid overflow without changing the GCDs.
		x := number.ModExp(a, r/2, N)
		p0 := number.GCD(x-1, N)
		p1 := number.GCD(x+1, N)
		if number.IsTrivial(N, p0, p1) {
			fmt.Printf("  k=%4d: N=%d, a=%d, t=%d; s/r=%4d/%4d ([0.%v]~%.4f); prob=%5.2f%%; p=%v, q=%v.\n", k, N, a, t, s, r, m, d, p, p0, p1)
			continue
		}

		fmt.Printf("* k=%4d: N=%d, a=%d, t=%d; s/r=%4d/%4d ([0.%v]~%.4f); prob=%5.2f%%; p=%v, q=%v.\n", k, N, a, t, s, r, m, d, p, p0, p1)
		prob += p
	}

	fmt.Printf("prob: %.2f%%\n", prob)
}

func print(desc string, qsim *q.Q, reg ...any) {
	fmt.Println(desc)

	max := slices.Max(qsim.Probability())
	for _, state := range q.Trunc(qsim.State(reg...)) {
		p := strings.Repeat("*", int(state.Probability()/max*32))
		fmt.Printf("%s; %s\n", state, p)
	}

	fmt.Println()
}

// CModExp2 applies a controlled modular exponentiation operation.
func CModExp2(qsim *q.Q, a, j, N int, control q.Qubit, target []q.Qubit) {
	ControlledModExp2(qsim.Qubit(), a, j, N, control.Index(), q.Index(target...))
}

// ControlledModExp2 applies a controlled modular exponentiation operation.
// |j>|k> -> |j>|a^(2^j) * k mod N>.
func ControlledModExp2(qb *qubit.Qubit, a, j, N, control int, target []int) {
	a2jModN := number.ModExp2(a, j, N)
	n := qb.NumQubits()
	state := qb.Amplitude()
	cmask := 1 << (n - 1 - control)

	newState := make([]complex128, qb.Dim())
	for i := range qb.Dim() {
		if (i & cmask) == 0 {
			newState[i] = state[i]
			continue
		}

		// binary to integer
		var k int
		for idx, t := range target {
			k |= ((i >> (n - 1 - t)) & 1) << (len(target) - 1 - idx)
		}

		// (a^(2^j) * k) mod N
		a2jkModN := (a2jModN * k) % N

		// integer to binary
		newIdx := i
		for idx, t := range target {
			bit := (a2jkModN >> (len(target) - 1 - idx)) & 1
			pos := n - 1 - t
			newIdx = (newIdx & ^(1 << pos)) | (bit << pos)
		}

		// update the state
		newState[newIdx] += state[i]
	}

	// update the qubit state
	qb.Set(vector.New(newState...))
}
