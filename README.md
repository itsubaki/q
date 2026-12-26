# q

[![PkgGoDev](https://pkg.go.dev/badge/github.com/itsubaki/q)](https://pkg.go.dev/github.com/itsubaki/q)
[![tests](https://github.com/itsubaki/q/workflows/tests/badge.svg)](https://github.com/itsubaki/q/actions)

A quantum computing simulator in Go using only the standard library.

## Installation

```shell
go get github.com/itsubaki/q@latest
```

## Examples

### Bell State

```go
qsim := q.New()

// generate qubits in the state |0>|0>
q0 := qsim.Zero()
q1 := qsim.Zero()

// apply the quantum circuit
qsim.H(q0)
qsim.CNOT(q0, q1)

for _, s := range q.Trunc(qsim.State()) {
	fmt.Println(s)
}

// [00] ( 0.7071 0.0000i): 0.5000
// [11] ( 0.7071 0.0000i): 0.5000

m0 := qsim.Measure(q0)
m1 := qsim.Measure(q1)
fmt.Println(m0.Equal(m1)) // true

for _, s := range q.Trunc(qsim.State()) {
	fmt.Println(s)
}

// [00] ( 1.0000 0.0000i): 1.0000
// or
// [11] ( 1.0000 0.0000i): 1.0000
```

### Quantum Teleportation

```go
qsim := q.New()

// generate qubits in the state |psi>|0>|0>
psi := qsim.New(1, 2)
q0 := qsim.Zero()
q1 := qsim.Zero()

// |psi> is normalized.
// |psi> = a|0> + b|1>, where |a|^2 = 0.2 and |b|^2 = 0.8
for _, s := range q.Trunc(qsim.State(psi)) {
	fmt.Println(s)
}

// [0] ( 0.4472 0.0000i): 0.2000
// [1] ( 0.8944 0.0000i): 0.8000

qsim.H(q0)
qsim.CNOT(q0, q1)
qsim.CNOT(psi, q0)
qsim.H(psi)

// Alice sends mz and mx to Bob
mz := qsim.Measure(psi)
mx := qsim.Measure(q0)

// Bob applies X and Z
qsim.CondX(mx.IsOne(), q1)
qsim.CondZ(mz.IsOne(), q1)

// Bob obtains the |psi> state in q1
for _, s := range q.Trunc(qsim.State(q1)) {
	fmt.Println(s)
}

// [0] ( 0.4472 0.0000i): 0.2000
// [1] ( 0.8944 0.0000i): 0.8000
```

### Grover's Search Algorithm

```go
qsim := q.New()

// initial state
q0 := qsim.Zero()
q1 := qsim.Zero()
q2 := qsim.Zero()
q3 := qsim.One()

// superposition
qsim.H(q0, q1, q2)

// prepare minus state for phase kickback
qsim.H(q3)

// iterations
N := number.Pow(2, qsim.NumQubits()-1)
R := int(math.Pi / 4 * math.Sqrt(float64(N)))
for range R {
	// oracle for |110>|x>
	qsim.X(q2)
	qsim.CCCNOT(q0, q1, q2, q3)
	qsim.X(q2)

	// diffuser
	qsim.H(q0, q1, q2)
	qsim.X(q0, q1, q2)
	qsim.CCZ(q0, q1, q2)
	qsim.X(q0, q1, q2)
	qsim.H(q0, q1, q2)
}

for _, s := range qsim.State([]q.Qubit{q0, q1, q2}, q3) {
	fmt.Println(s)
}

// [000 0] (-0.0625 0.0000i): 0.0039
// [000 1] ( 0.0625 0.0000i): 0.0039
// [001 0] (-0.0625 0.0000i): 0.0039
// [001 1] ( 0.0625 0.0000i): 0.0039
// [010 0] (-0.0625 0.0000i): 0.0039
// [010 1] ( 0.0625 0.0000i): 0.0039
// [011 0] (-0.0625 0.0000i): 0.0039
// [011 1] ( 0.0625 0.0000i): 0.0039
// [100 0] (-0.0625 0.0000i): 0.0039
// [100 1] ( 0.0625 0.0000i): 0.0039
// [101 0] (-0.0625 0.0000i): 0.0039
// [101 1] ( 0.0625 0.0000i): 0.0039
// [110 0] ( 0.6875 0.0000i): 0.4727 (answer)
// [110 1] (-0.6875 0.0000i): 0.4727 (answer)
// [111 0] (-0.0625 0.0000i): 0.0039
// [111 1] ( 0.0625 0.0000i): 0.0039
```

### Shor's Factoring Algorithm

```go
N := 15
a := 7 // co-prime with N

for i := range 10 {
	qsim := q.New()

	// initial state
	q0 := qsim.Zero()
	q1 := qsim.Zero()
	q2 := qsim.Zero()

	q3 := qsim.Zero()
	q4 := qsim.Zero()
	q5 := qsim.Zero()
	q6 := qsim.One()

	// superposition
	qsim.H(q0, q1, q2)

	// Controlled-U
	qsim.CNOT(q2, q4)
	qsim.CNOT(q2, q5)
	F.Fredkin(qsim, q1, q3, q5)
	F.Fredkin(qsim, q1, q4, q6)

	// inverse QFT
	F.Swap(qsim, q0, q2)
	F.InvQFT(qsim, q0, q1, q2)

	// measure q0, q1, q2
	m := qsim.Measure(q0, q1, q2)
	k := number.MustParseInt(m.BinaryString())
	phi := number.Ldexp(k, -m.NumQubits())

	// find s/r
	// 0.010 -> 0.25 -> 1/4
	// 0.110 -> 0.75 -> 3/4
	// ...
	s, r, d, ok := number.FindOrder(a, N, phi)
	if !ok || number.IsOdd(r) {
		continue
	}

	// Reduce a^(r/2) modulo N to avoid overflow without changing the GCDs.
	x := number.ModExp(a, r/2, N)
	p0 := number.GCD(x-1, N)
	p1 := number.GCD(x+1, N)
	if number.IsTrivial(N, p0, p1) {
		continue
  	}

	// output result
	fmt.Printf("i=%d: N=%d, a=%d. p=%v, q=%v. s/r=%d/%d ([0.%v]~%.3f)\n", i, N, a, p0, p1, s, r, m, d)
}

// i=2: N=15, a=7. p=3, q=5. s/r=1/4 ([0.010]~0.250)
```

### Building Arbitrary Single-Qubit and Controlled Gates

```go
h := gate.U(math.Pi/2, 0, math.Pi)
x := gate.U(math.Pi, 0, math.Pi)

qsim := q.New()
q0 := qsim.Zero()
q1 := qsim.Zero()

qsim.G(h, q0)
qsim.C(x, q0, q1)

for _, s := range qsim.State() {
	fmt.Println(s)
}

// [00] ( 0.7071 0.0000i): 0.5000
// [01] ( 0.0000 0.0000i): 0.0000
// [10] ( 0.0000 0.0000i): 0.0000
// [11] ( 0.7071 0.0000i): 0.5000
```

## Reference

- Nielsen, M. A., & Chuang, I. L. *Quantum Computation and Quantum Information*. 10th Anniversary ed., Cambridge University Press, 2010.
