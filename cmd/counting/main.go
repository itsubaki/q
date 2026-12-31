package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"runtime/pprof"

	"github.com/itsubaki/q"
	F "github.com/itsubaki/q/function"
	"github.com/itsubaki/q/math/number"
)

func oracle(qsim *q.Q, r, s []q.Qubit, c, a q.Qubit) {
	F.XOR(qsim, r[0], r[1], s[0]) // a != b
	F.XOR(qsim, r[2], r[3], s[1]) // c != d
	F.XOR(qsim, r[0], r[2], s[2]) // a != c
	F.XOR(qsim, r[1], r[3], s[3]) // b != d

	// apply X if s and c are all 1
	qsim.MCX([]q.Qubit{s[0], s[1], s[2], s[3], c}, a)

	// uncompute
	F.XOR(qsim, r[1], r[3], s[3])
	F.XOR(qsim, r[0], r[2], s[2])
	F.XOR(qsim, r[2], r[3], s[1])
	F.XOR(qsim, r[0], r[1], s[0])
}

// This diffuser implements I - 2|s><s| instead of 2|s><s| - I, i.e. it is -D.
// As a result, the overall Grover operator becomes -G rather than G.
//
// The eigenvalues of G are exp(+/- i*theta), but for -G they become
// -exp(+/- i*theta) = exp(i*pi) * exp(+/- i*theta).
//
// In the phase estimation form exp(2*pi*i*phi), this is:
//
//	-exp(+/- i*theta) = exp(2*pi*i*(1/2 +/- theta/(2*pi)))
//
// Therefore, the estimated phase is
//
//	phi = 1/2 +/- theta/(2*pi)
//
// and we need to subtract 0.5 from phi to recover theta.
func diffuser(qsim *q.Q, c q.Qubit, r []q.Qubit) {
	qsim.H(r...)
	qsim.X(r...)
	qsim.MCZ([]q.Qubit{r[0], r[1], r[2], c}, r[3])
	qsim.X(r...)
	qsim.H(r...)
}

// controlledG applies the Grover operator for 2x2 mini-sudoku solutions.
// The number of solutions `M` is 2.
func controlledG(qsim *q.Q, r, s []q.Qubit, c, a q.Qubit) {
	oracle(qsim, r, s, c, a)
	diffuser(qsim, c, r)
}

func main() {
	// flags
	var t, top int
	var cpuprofile string
	flag.IntVar(&t, "t", 7, "positive number of precision bits")
	flag.IntVar(&top, "top", 8, "top results")
	flag.StringVar(&cpuprofile, "cpuprofile", "", "write CPU profile to file")
	flag.Parse()

	// validate inputs
	if t < 1 {
		fmt.Printf("t=%d. t must be greater than 0.\n", t)
		return
	}

	if cpuprofile != "" {
		f, err := os.Create(cpuprofile)
		if err != nil {
			panic(err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Println(err)
			}
		}()

		if err := pprof.StartCPUProfile(f); err != nil {
			panic(err)
		}
		defer pprof.StopCPUProfile()
	}

	// quantum simulator
	qsim := q.New()

	// initialize
	c := qsim.Zeros(t) // for phase estimation
	r := qsim.Zeros(4) // data qubits for the Grover search space
	s := qsim.Zeros(4) // ancilla qubits for comparing Sudoku constraints
	a := qsim.Zero()   // ancilla qubit for oracle

	// superposition
	qsim.H(c...)
	qsim.H(r...)

	// prepare minus state for phase kickback
	qsim.X(a)
	qsim.H(a)

	// phase estimation
	for i := range c {
		for range 1 << i {
			controlledG(qsim, r, s, c[i], a)
		}
	}

	// inverse quantum Fourier transform
	F.InvQFT(qsim, c...)

	// estimate
	N := float64(number.Pow(2, len(r)))
	for _, state := range q.Top(qsim.State(c, r, s, a), top) {
		k := number.MustParseInt(state.BinaryString()[0]) // k is the integer representation of the binary string c
		phi := number.Ldexp(k, -t)                        // phi = k/(2^t)
		theta := 2 * math.Pi * math.Abs(phi-0.5)          // theta = 2*pi*|phi-0.5|
		M := N * math.Pow(math.Sin(theta/2), 2)           // M = N*(sin(theta/2))^2

		fmt.Printf("%v; phi=%.4f, theta=%.4f; M=%.4f, eps=%.4f\n", state, phi, theta, M, math.Abs(M-2))
	}
}
