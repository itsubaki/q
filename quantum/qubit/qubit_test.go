package qubit_test

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/number"
	"github.com/itsubaki/q/math/rand"
	"github.com/itsubaki/q/math/vector"
	"github.com/itsubaki/q/quantum/gate"
	"github.com/itsubaki/q/quantum/qubit"
)

func ExampleZero() {
	z := qubit.Zero()
	for _, s := range z.State() {
		fmt.Println(s)
	}
	fmt.Println(".")

	z2 := qubit.Zeros(2)
	for _, s := range z2.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 1.0000 0.0000i): 1.0000
	// [1] ( 0.0000 0.0000i): 0.0000
	// .
	// [00] ( 1.0000 0.0000i): 1.0000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.0000 0.0000i): 0.0000
}

func ExampleFrom() {
	z := qubit.From("0011")
	for _, s := range z.State() {
		if s.Probability() < epsilon.MachineEpsilon {
			continue
		}

		fmt.Println(s)
	}

	// Output:
	// [0011] ( 1.0000 0.0000i): 1.0000
}

func ExampleFrom_plus() {
	z := qubit.From("+-")
	for _, s := range z.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] (-0.5000 0.0000i): 0.2500
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] (-0.5000 0.0000i): 0.2500
}

func ExampleMinuses() {
	qb := qubit.Minuses(2)
	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] (-0.5000 0.0000i): 0.2500
	// [10] (-0.5000 0.0000i): 0.2500
	// [11] ( 0.5000 0.0000i): 0.2500
}

func ExampleQubit_OuterProduct() {
	v := qubit.Zero()
	op := v.OuterProduct(v)

	for _, r := range op.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i)]
	// [(0+0i) (0+0i)]
}

func ExampleQubit_G() {
	qb := qubit.Zeros(2)
	h := gate.H()
	cx := gate.CNOT(2, 0, 1)
	qb.G(h, 0).Apply(cx)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_U() {
	qb := qubit.Zeros(2)
	qb.U(math.Pi/2, 0, 0, 0)
	qb.U(math.Pi/2, 0, 0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] ( 0.5000 0.0000i): 0.2500
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] ( 0.5000 0.0000i): 0.2500
}

func ExampleQubit_I() {
	qb := qubit.Zero()
	qb.H(0)
	qb.I(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_H() {
	qb := qubit.Zero()
	qb.H(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_X() {
	qb := qubit.Zero()
	qb.X(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.0000 0.0000i): 0.0000
	// [1] ( 1.0000 0.0000i): 1.0000
}

func ExampleQubit_Y() {
	qb := qubit.Zero()
	qb.H(0)
	qb.Y(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.0000-0.7071i): 0.5000
	// [1] ( 0.0000 0.7071i): 0.5000
}

func ExampleQubit_Z() {
	qb := qubit.Zero()
	qb.H(0)
	qb.Z(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] (-0.7071 0.0000i): 0.5000
}

func ExampleQubit_R() {
	qb := qubit.Zero()
	qb.H(0)
	qb.R(math.Pi, 0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] (-0.7071 0.0000i): 0.5000
}

func ExampleQubit_S() {
	qb := qubit.Zero()
	qb.H(0)
	qb.S(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] ( 0.0000 0.7071i): 0.5000
}

func ExampleQubit_T() {
	qb := qubit.Zero()
	qb.H(0)
	qb.T(0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.7071 0.0000i): 0.5000
	// [1] ( 0.5000 0.5000i): 0.5000
}

func ExampleQubit_RX() {
	qb := qubit.Zero()
	qb.H(0)
	qb.RX(math.Pi, 0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.0000-0.7071i): 0.5000
	// [1] ( 0.0000-0.7071i): 0.5000
}

func ExampleQubit_RY() {
	qb := qubit.Zero()
	qb.H(0)
	qb.RY(math.Pi, 0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] (-0.7071 0.0000i): 0.5000
	// [1] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_RZ() {
	qb := qubit.Zero()
	qb.H(0)
	qb.RZ(math.Pi, 0)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.0000-0.7071i): 0.5000
	// [1] ( 0.0000 0.7071i): 0.5000
}

func ExampleQubit_C() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.C(gate.X(), 0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_CU() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.CU(math.Pi, 0, math.Pi, 0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_CH() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.CH(0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] ( 0.5000 0.0000i): 0.2500
}

func ExampleQubit_CX() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.CX(0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_CZ() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.H(1)
	qb.CZ(0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] ( 0.5000 0.0000i): 0.2500
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] (-0.5000 0.0000i): 0.2500
}

func ExampleQubit_CR() {
	qb := qubit.Pluses(2)
	qb.CR(math.Pi/2, 0, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] ( 0.5000 0.0000i): 0.2500
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] ( 0.0000 0.5000i): 0.2500
}

func ExampleQubit_MC() {
	qb := qubit.From("+10")
	qb.MC(
		gate.Swap(2, 0, 1),
		[]int{0},
		[]int{1, 2},
	)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [000] ( 0.0000 0.0000i): 0.0000
	// [001] ( 0.0000 0.0000i): 0.0000
	// [010] ( 0.7071 0.0000i): 0.5000
	// [011] ( 0.0000 0.0000i): 0.0000
	// [100] ( 0.0000 0.0000i): 0.0000
	// [101] ( 0.7071 0.0000i): 0.5000
	// [110] ( 0.0000 0.0000i): 0.0000
	// [111] ( 0.0000 0.0000i): 0.0000
}

func ExampleQubit_MCH() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.MCH([]int{0}, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] ( 0.5000 0.0000i): 0.2500
}

func ExampleQubit_MCX() {
	qb := qubit.Zeros(3)
	qb.X(0)
	qb.X(1)
	qb.MCX([]int{0, 1}, 2)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [000] ( 0.0000 0.0000i): 0.0000
	// [001] ( 0.0000 0.0000i): 0.0000
	// [010] ( 0.0000 0.0000i): 0.0000
	// [011] ( 0.0000 0.0000i): 0.0000
	// [100] ( 0.0000 0.0000i): 0.0000
	// [101] ( 0.0000 0.0000i): 0.0000
	// [110] ( 0.0000 0.0000i): 0.0000
	// [111] ( 1.0000 0.0000i): 1.0000
}

func ExampleQubit_MCZ() {
	qb := qubit.Zeros(2)
	qb.H(0)
	qb.H(1)
	qb.MCZ([]int{0}, 1)

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.5000 0.0000i): 0.2500
	// [01] ( 0.5000 0.0000i): 0.2500
	// [10] ( 0.5000 0.0000i): 0.2500
	// [11] (-0.5000 0.0000i): 0.2500
}

func ExampleQubit_Swap() {
	for _, qb := range []*qubit.Qubit{
		qubit.From("00"),
		qubit.From("01"),
		qubit.From("10"),
		qubit.From("11"),
	} {
		qb.Swap(0, 1)
		for _, s := range qb.State() {
			if s.Probability() < epsilon.MachineEpsilon {
				continue
			}

			fmt.Println(s)
		}
	}

	// Output:
	// [00] ( 1.0000 0.0000i): 1.0000
	// [10] ( 1.0000 0.0000i): 1.0000
	// [01] ( 1.0000 0.0000i): 1.0000
	// [11] ( 1.0000 0.0000i): 1.0000
}

func ExampleQubit_Swap_eq() {
	qb := qubit.Zeros(2)
	qb.X(0)

	qb.Swap(0, 0)
	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.0000 0.0000i): 0.0000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 1.0000 0.0000i): 1.0000
	// [11] ( 0.0000 0.0000i): 0.0000
}

func ExampleQubit_Set() {
	qb := qubit.Zeros(2)
	qb.Set(vector.New(1, 0, 0, 1))

	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_State() {
	v := qubit.Pluses(4)
	for _, s := range v.State([]int{0, 1, 2, 3}) {
		fmt.Println(s)
	}

	// Output:
	// [0000] ( 0.2500 0.0000i): 0.0625
	// [0001] ( 0.2500 0.0000i): 0.0625
	// [0010] ( 0.2500 0.0000i): 0.0625
	// [0011] ( 0.2500 0.0000i): 0.0625
	// [0100] ( 0.2500 0.0000i): 0.0625
	// [0101] ( 0.2500 0.0000i): 0.0625
	// [0110] ( 0.2500 0.0000i): 0.0625
	// [0111] ( 0.2500 0.0000i): 0.0625
	// [1000] ( 0.2500 0.0000i): 0.0625
	// [1001] ( 0.2500 0.0000i): 0.0625
	// [1010] ( 0.2500 0.0000i): 0.0625
	// [1011] ( 0.2500 0.0000i): 0.0625
	// [1100] ( 0.2500 0.0000i): 0.0625
	// [1101] ( 0.2500 0.0000i): 0.0625
	// [1110] ( 0.2500 0.0000i): 0.0625
	// [1111] ( 0.2500 0.0000i): 0.0625
}

func ExampleQubit_State_grouping() {
	v := qubit.Pluses(4)
	for _, s := range v.State([]int{0}, []int{1, 2, 3}) {
		fmt.Println(s)
	}

	for _, s := range v.State([]int{1, 2, 3}, []int{0}) {
		fmt.Println(s)
	}

	// Output:
	// [0 000] ( 0.2500 0.0000i): 0.0625
	// [0 001] ( 0.2500 0.0000i): 0.0625
	// [0 010] ( 0.2500 0.0000i): 0.0625
	// [0 011] ( 0.2500 0.0000i): 0.0625
	// [0 100] ( 0.2500 0.0000i): 0.0625
	// [0 101] ( 0.2500 0.0000i): 0.0625
	// [0 110] ( 0.2500 0.0000i): 0.0625
	// [0 111] ( 0.2500 0.0000i): 0.0625
	// [1 000] ( 0.2500 0.0000i): 0.0625
	// [1 001] ( 0.2500 0.0000i): 0.0625
	// [1 010] ( 0.2500 0.0000i): 0.0625
	// [1 011] ( 0.2500 0.0000i): 0.0625
	// [1 100] ( 0.2500 0.0000i): 0.0625
	// [1 101] ( 0.2500 0.0000i): 0.0625
	// [1 110] ( 0.2500 0.0000i): 0.0625
	// [1 111] ( 0.2500 0.0000i): 0.0625
	// [000 0] ( 0.2500 0.0000i): 0.0625
	// [001 0] ( 0.2500 0.0000i): 0.0625
	// [010 0] ( 0.2500 0.0000i): 0.0625
	// [011 0] ( 0.2500 0.0000i): 0.0625
	// [100 0] ( 0.2500 0.0000i): 0.0625
	// [101 0] ( 0.2500 0.0000i): 0.0625
	// [110 0] ( 0.2500 0.0000i): 0.0625
	// [111 0] ( 0.2500 0.0000i): 0.0625
	// [000 1] ( 0.2500 0.0000i): 0.0625
	// [001 1] ( 0.2500 0.0000i): 0.0625
	// [010 1] ( 0.2500 0.0000i): 0.0625
	// [011 1] ( 0.2500 0.0000i): 0.0625
	// [100 1] ( 0.2500 0.0000i): 0.0625
	// [101 1] ( 0.2500 0.0000i): 0.0625
	// [110 1] ( 0.2500 0.0000i): 0.0625
	// [111 1] ( 0.2500 0.0000i): 0.0625
}

func Example_bell() {
	q := qubit.Zeros(2).Apply(
		matrix.TensorProduct(gate.H(), gate.I()),
		gate.CNOT(2, 0, 1),
	)

	for _, s := range q.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.7071 0.0000i): 0.5000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] ( 0.7071 0.0000i): 0.5000
}

func Example_grover2() {
	oracle := gate.CZ(2, 0, 1)
	diffuser := matrix.Apply(
		gate.H(2),
		gate.X(2),
		gate.CZ(2, 0, 1),
		gate.X(2),
		gate.H(2),
	)

	q := qubit.Zeros(2).Apply(
		gate.H(2),
		oracle,
		diffuser,
	)

	q.Measure(0)
	q.Measure(1)

	for _, s := range q.State() {
		fmt.Println(s)
	}

	// Output:
	// [00] ( 0.0000 0.0000i): 0.0000
	// [01] ( 0.0000 0.0000i): 0.0000
	// [10] ( 0.0000 0.0000i): 0.0000
	// [11] (-1.0000 0.0000i): 1.0000
}

func Example_grover3() {
	oracle := matrix.Apply(
		matrix.TensorProduct(gate.X(), gate.I(3)),
		gate.MCX(4, []int{0, 1, 2}, 3),
		matrix.TensorProduct(gate.X(), gate.I(3)),
	)

	diffuser := matrix.Apply(
		matrix.TensorProduct(gate.H(4)),
		matrix.TensorProduct(gate.X(3), gate.I()),
		matrix.TensorProduct(gate.MCZ(3, []int{0, 1}, 2), gate.I()),
		matrix.TensorProduct(gate.X(3), gate.I()),
		matrix.TensorProduct(gate.H(3), gate.I()),
	)

	q := qubit.TensorProduct(
		qubit.Zeros(3),
		qubit.One(),
	).Apply(
		gate.H(4),
		oracle,
		diffuser,
	)

	for _, s := range q.State() {
		fmt.Println(s)
	}

	// Output:
	// [0000] ( 0.0000 0.0000i): 0.0000
	// [0001] (-0.1768 0.0000i): 0.0313
	// [0010] ( 0.0000 0.0000i): 0.0000
	// [0011] (-0.1768 0.0000i): 0.0313
	// [0100] ( 0.0000 0.0000i): 0.0000
	// [0101] (-0.1768 0.0000i): 0.0313
	// [0110] ( 0.0000 0.0000i): 0.0000
	// [0111] (-0.8839 0.0000i): 0.7813
	// [1000] ( 0.0000 0.0000i): 0.0000
	// [1001] (-0.1768 0.0000i): 0.0313
	// [1010] ( 0.0000 0.0000i): 0.0000
	// [1011] (-0.1768 0.0000i): 0.0313
	// [1100] ( 0.0000 0.0000i): 0.0000
	// [1101] (-0.1768 0.0000i): 0.0313
	// [1110] ( 0.0000 0.0000i): 0.0000
	// [1111] (-0.1768 0.0000i): 0.0313
}

func Example_bitFlip() {
	psi := qubit.New(vector.New(1, 2))

	// encoding
	psi.TensorProduct(qubit.Zeros(2))
	psi.Apply(
		gate.CNOT(3, 0, 1),
		gate.CNOT(3, 0, 2),
	)

	// error: first qubit is flipped
	psi.Apply(matrix.TensorProduct(gate.X(), gate.I(2)))

	// add ancilla qubit
	psi.TensorProduct(qubit.Zeros(2))

	// z1z2
	psi.Apply(
		gate.CNOT(5, 0, 3),
		gate.CNOT(5, 1, 3),
	)

	// z2z3
	psi.Apply(
		gate.CNOT(5, 1, 4),
		gate.CNOT(5, 2, 4),
	)

	// measure
	m3 := psi.Measure(3)
	m4 := psi.Measure(4)

	// recover
	if m3.IsOne() && m4.IsZero() {
		psi.Apply(matrix.TensorProduct(gate.X(), gate.I(4)))
	}

	if m3.IsOne() && m4.IsOne() {
		psi.Apply(matrix.TensorProduct(gate.I(), gate.X(), gate.I(3)))
	}

	if m3.IsZero() && m4.IsOne() {
		psi.Apply(matrix.TensorProduct(gate.I(2), gate.X(), gate.I(2)))
	}

	// decoding
	psi.Apply(
		gate.CNOT(5, 0, 2),
		gate.CNOT(5, 0, 1),
	)

	for _, s := range psi.State() {
		if s.Probability() < epsilon.MachineEpsilon {
			continue
		}

		fmt.Println(s)
	}

	// Output:
	// [00010] ( 0.4472 0.0000i): 0.2000
	// [10010] ( 0.8944 0.0000i): 0.8000
}

func Example_phaseFlip() {
	psi := qubit.New(vector.New(1, 2))

	// encoding
	psi.TensorProduct(qubit.Zeros(2))
	psi.Apply(
		gate.CNOT(3, 0, 1),
		gate.CNOT(3, 0, 2),
		gate.H(3),
	)

	// error: first qubit is flipped
	psi.Apply(matrix.TensorProduct(gate.Z(), gate.I(2)))

	// H
	psi.Apply(gate.H(3))

	// add ancilla qubit
	psi.TensorProduct(qubit.Zeros(2))

	// x1x2
	psi.Apply(
		gate.CNOT(5, 0, 3),
		gate.CNOT(5, 1, 3),
	)

	// x2x3
	psi.Apply(
		gate.CNOT(5, 1, 4),
		gate.CNOT(5, 2, 4),
	)

	// H
	psi.Apply(matrix.TensorProduct(gate.H(3), gate.I(2)))

	// measure
	m3 := psi.Measure(3)
	m4 := psi.Measure(4)

	// recover
	if m3.IsOne() && m4.IsZero() {
		psi.Apply(matrix.TensorProduct(gate.Z(), gate.I(4)))
	}

	if m3.IsOne() && m4.IsOne() {
		psi.Apply(matrix.TensorProduct(gate.I(), gate.Z(), gate.I(3)))
	}

	if m3.IsZero() && m4.IsOne() {
		psi.Apply(matrix.TensorProduct(gate.I(2), gate.Z(), gate.I(2)))
	}

	// decoding
	psi.Apply(
		matrix.TensorProduct(gate.H(3), gate.I(2)),
		gate.CNOT(5, 0, 2),
		gate.CNOT(5, 0, 1),
	)

	for _, s := range psi.State() {
		if s.Probability() < epsilon.MachineEpsilon {
			continue
		}

		fmt.Println(s)
	}

	// Output:
	// [00010] ( 0.4472 0.0000i): 0.2000
	// [10010] ( 0.8944 0.0000i): 0.8000
}

func Example_quantumTeleportation() {
	psi := qubit.New(vector.New(1, 2))
	psi.SetRand(rand.Const())

	for _, s := range psi.State() {
		fmt.Println(s)
	}

	bell := qubit.Zeros(2).Apply(
		matrix.TensorProduct(gate.H(), gate.I()),
		gate.CNOT(2, 0, 1),
	)
	psi.TensorProduct(bell)

	psi.Apply(
		gate.CNOT(3, 0, 1),
		matrix.TensorProduct(gate.H(), gate.I(2)),
		gate.CNOT(3, 1, 2),
		gate.CZ(3, 0, 2),
	)

	psi.Measure(0)
	psi.Measure(1)

	for _, s := range psi.State([]int{2}) {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.4472 0.0000i): 0.2000
	// [1] ( 0.8944 0.0000i): 0.8000
	// [0] ( 0.0000 0.0000i): 0.0000
	// [1] ( 0.0000 0.0000i): 0.0000
	// [0] ( 0.0000 0.0000i): 0.0000
	// [1] ( 0.0000 0.0000i): 0.0000
	// [0] ( 0.0000 0.0000i): 0.0000
	// [1] ( 0.0000 0.0000i): 0.0000
	// [0] ( 0.4472 0.0000i): 0.2000
	// [1] ( 0.8944 0.0000i): 0.8000
}

func Example_povm() {
	E1 := gate.New(
		[]complex128{0, 0},
		[]complex128{0, 1},
	).Mul(complex(math.Sqrt(2)/(1.0+math.Sqrt(2)), 0))

	E2 := gate.New(
		[]complex128{1, -1},
		[]complex128{-1, 1},
	).Mul(complex(math.Sqrt(2)/(1.0+math.Sqrt(2)), 0)).Mul(complex(0.5, 0))

	E3 := gate.I().Sub(E1).Sub(E2)

	{
		add := E1.Add(E2).Add(E3)
		fmt.Println(add.Equal(gate.I()))
	}

	{
		q0 := qubit.Zero().Apply(E1)
		q1 := qubit.Zero().Apply(E2)
		q2 := qubit.Zero().Apply(E3)

		fmt.Printf("%.4v\n", q0.InnerProduct(qubit.Zero()))
		fmt.Printf("%.4v\n", q1.InnerProduct(qubit.Zero()))
		fmt.Printf("%.4v\n", q2.InnerProduct(qubit.Zero()))
	}

	{
		q0 := qubit.Plus().Apply(E1)
		q1 := qubit.Plus().Apply(E2)
		q2 := qubit.Plus().Apply(E3)

		fmt.Printf("%.4v\n", q0.InnerProduct(qubit.Plus()))
		fmt.Printf("%.4v\n", q1.InnerProduct(qubit.Plus()))
		fmt.Printf("%.4v\n", q2.InnerProduct(qubit.Plus()))
	}

	// Output:
	// true
	// (0+0i)
	// (0.2929+0i)
	// (0.7071+0i)
	// (0.2929+0i)
	// (0+0i)
	// (0.7071+0i)
}

func Example_round() {
	qb := qubit.New(vector.New(
		complex(1e-15, 0.5),
		complex(0.5, 1e-15),
	))
	for _, s := range qb.State() {
		fmt.Println(s)
	}

	// Output:
	// [0] ( 0.0000 0.7071i): 0.5000
	// [1] ( 0.7071 0.0000i): 0.5000
}

func ExampleQubit_Rand() {
	qb := qubit.New(vector.New())
	qb.SetRand(rand.Const())

	for range 10 {
		fmt.Println(qb.Rand()())
	}

	// Output:
	// 0.9999275824802834
	// 0.8856419373528862
	// 0.38147752771154886
	// 0.4812673234167829
	// 0.44417259544314847
	// 0.5210016660132573
	// 0.8861088591612437
	// 0.6769530468231688
	// 0.9850412088603281
	// 0.98505615011337
}

func ExampleQubit_Equivalent() {
	a := qubit.Plus()
	b := qubit.New(vector.New(1i, 1i))

	fmt.Println(a.Equal(b))
	fmt.Println(a.Equivalent(b))

	// Output:
	// false
	// true
}

func TestQubit_State(t *testing.T) {
	cases := []struct {
		name string
		in   *vector.Vector
		idx  [][]int
		want [][]string
	}{
		{
			name: "equal amplitudes",
			in:   vector.New(1, 1),
			want: [][]string{{"0"}, {"1"}},
		},
		{
			name: "small real amplitude",
			in:   vector.New(1, 1.2e-8),
			want: [][]string{{"0"}, {"1"}},
		},
		{
			name: "small imaginary component",
			in:   vector.New(1, 2e-8+5e-9i),
			want: [][]string{{"0"}, {"1"}},
		},
		{
			name: "tiny amplitude",
			in:   vector.New(1, 9e-9),
			want: [][]string{{"0"}, {"1"}},
		},
		{
			name: "zero amplitude",
			in:   vector.New(1, 0),
			want: [][]string{{"0"}, {"1"}},
		},
		{
			name: "selected bits preserve repeated labels and zero amplitudes",
			in:   vector.New(0, 1, 0, 1),
			idx:  [][]int{{1}},
			want: [][]string{{"0"}, {"1"}, {"0"}, {"1"}},
		},
	}

	for _, c := range cases {
		qb := qubit.New(c.in)
		amps := qb.Amplitude()
		phase := cmplx.Exp(1i * math.Pi / 4)
		rotated := qubit.New(c.in.Mul(phase))

		before := qb.State(c.idx...)
		after := rotated.State(c.idx...)
		if len(before) != len(c.want) || len(after) != len(c.want) {
			t.Errorf("%s: State(%v) counts before=%d, after=%d, want=%d", c.name, c.idx, len(before), len(after), len(c.want))
			continue
		}

		for i, label := range c.want {
			if got := before[i].BinaryString(); !slices.Equal(got, label) {
				t.Errorf("%s: State(%v)[%d].BinaryString()=%v, want=%v", c.name, c.idx, i, got, label)
			}

			if got := before[i].Amplitude(); got != amps[i] {
				t.Errorf("%s: State(%v)[%d].Amplitude()=%v, want=%v", c.name, c.idx, i, got, amps[i])
			}

			if got, want := after[i].Amplitude(), amps[i]*phase; !epsilon.IsClose(got, want, 0, 1e-12) {
				t.Errorf("%s: rotated State(%v)[%d].Amplitude()=%v, want=%v", c.name, c.idx, i, got, want)
			}
		}

		if !qubit.Equivalent(before, after) {
			t.Errorf("%s: State(%v) changed beyond the global phase %v", c.name, c.idx, phase)
		}
	}
}

func TestBloch(t *testing.T) {
	cases := []struct {
		theta float64
		phi   float64
		want  *qubit.Qubit
	}{
		{
			theta: 0,
			phi:   0,
			want:  qubit.Zero(),
		},
		{
			theta: math.Pi,
			phi:   0,
			want:  qubit.One(),
		},
		{
			theta: math.Pi / 2,
			phi:   0,
			want:  qubit.Plus(),
		},
		{
			theta: math.Pi / 2,
			phi:   math.Pi,
			want:  qubit.Minus(),
		},
		{
			theta: math.Pi / 2,
			phi:   math.Pi / 2,
			want:  qubit.Zero().Apply(gate.H(), gate.S()),
		},
	}

	for _, c := range cases {
		got := qubit.Bloch(c.theta, c.phi)
		if !got.Equal(c.want) {
			t.Errorf("qubit.Bloch(%v, %v) = %v, want %v", c.theta, c.phi, got, c.want)
		}
	}
}

func TestQubit_NumQubits(t *testing.T) {
	for i := 1; i < 10; i++ {
		if got := qubit.Zeros(i).NumQubits(); got != i {
			t.Errorf("qubit.Zeros(%v).NumQubits() = %v, want %v", i, got, i)
		}
	}
}

func TestQubit_Equal(t *testing.T) {
	cases := []struct {
		name string
		a, b *qubit.Qubit
		tol  []float64
		want bool
	}{
		{
			name: "small Z rotation",
			a:    qubit.Plus(),
			b:    qubit.Plus().RZ(1.5e-5, 0),
			want: true,
		},
		{
			name: "uneven phase errors within tolerance",
			a:    qubit.Pluses(2),
			b:    qubit.New(vector.New(1+8e-6i, 1+8e-6i, 1+8e-6i, 1-8e-6i)),
			want: true,
		},
		{
			name: "global phase and small Z rotation",
			a:    qubit.Plus(),
			b: qubit.Plus().
				RZ(1.5e-5, 0).
				Apply(gate.I().Mul(1i)),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.a.Equal(c.b, c.tol...); got != c.want {
			t.Errorf("%s: %v.Equal(%v, %v) = %v, want %v", c.name, c.a, c.b, c.tol, got, c.want)
		}

		if got := c.b.Equal(c.a, c.tol...); got != c.want {
			t.Errorf("%s: %v.Equal(%v, %v) = %v, want %v", c.name, c.b, c.a, c.tol, got, c.want)
		}
	}
}

func TestQubit_Equivalent(t *testing.T) {
	cases := []struct {
		name string
		a, b *qubit.Qubit
		tol  []float64
		want bool
	}{
		{
			name: "global phase",
			a:    qubit.New(vector.New(0, 1, 2i, 0)),
			b:    qubit.New(vector.New(0, 3+4i, -8+6i, 0)),
			want: true,
		},
		{
			name: "relative phase",
			a:    qubit.Plus(),
			b:    qubit.Minus(),
			want: false,
		},
		{
			name: "different dimensions",
			a:    qubit.One(),
			b:    qubit.Ones(2),
			want: false,
		},
		{
			name: "exact sign change",
			a:    qubit.One().Z(0),
			b:    qubit.One(),
			tol:  []float64{0},
			want: true,
		},
		{
			name: "different peak amplitudes near the tolerance boundary",
			a:    qubit.New(vector.New(1, 1, 1, 1)),
			b:    qubit.New(vector.New(1, 1.000001+8e-6i, 1-8e-6i, 1)),
			want: true,
		},
		{
			name: "outside default tolerance",
			a:    qubit.New(vector.New(1i, 1e-3)),
			b:    qubit.Zero(),
			want: false,
		},
		{
			name: "within absolute tolerance",
			a:    qubit.New(vector.New(1i, 1e-3)),
			b:    qubit.Zero(),
			tol:  []float64{1e-3, 0},
			want: true,
		},
		{
			name: "small Z rotation",
			a:    qubit.Plus(),
			b:    qubit.Plus().RZ(1.5e-5, 0),
			want: true,
		},
		{
			name: "uneven phase errors within tolerance",
			a:    qubit.Pluses(2),
			b:    qubit.New(vector.New(1+8e-6i, 1+8e-6i, 1+8e-6i, 1-8e-6i)),
			want: true,
		},
		{
			name: "global phase and small Z rotation",
			a:    qubit.Plus(),
			b: qubit.Plus().
				RZ(1.5e-5, 0).
				Apply(gate.I().Mul(1i)),
			want: true,
		},
		{
			name: "four equally spaced phases outside tolerance",
			a:    qubit.Pluses(2),
			b:    qubit.New(vector.New(1, 1i, -1, -1i)),
			tol:  []float64{0.9, 0},
			want: false,
		},
		{
			name: "four equally spaced phases within tolerance",
			a:    qubit.Pluses(2),
			b:    qubit.New(vector.New(1, 1i, -1, -1i)),
			tol:  []float64{0.94, 0},
			want: true,
		},
		{
			name: "four equally spaced phases with unrestricted phase",
			a:    qubit.Pluses(2),
			b:    qubit.New(vector.New(1, 1i, -1, -1i)),
			tol:  []float64{1.1, 0},
			want: true,
		},
		{
			name: "tiny relative phase at zero tolerance",
			a:    qubit.Plus(),
			b: qubit.Plus().
				R(1e-18, 0).
				Apply(gate.I().Mul(-1)),
			tol:  []float64{0},
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.a.Equivalent(c.b, c.tol...); got != c.want {
			t.Errorf("%s: %v.Equivalent(%v, %v) = %v, want %v", c.name, c.a, c.b, c.tol, got, c.want)
		}

		if got := c.b.Equivalent(c.a, c.tol...); got != c.want {
			t.Errorf("%s: %v.Equivalent(%v, %v) = %v, want %v", c.name, c.b, c.a, c.tol, got, c.want)
		}
	}
}

func TestQubit_Equivalent_globalPhase(t *testing.T) {
	cases := []struct {
		name   string
		a, b   *qubit.Qubit
		phases []complex128
		tol    []float64
		want   bool
	}{
		{
			name:   "small relative phase within tolerance",
			a:      qubit.New(vector.New(3, 1)),
			b:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			phases: []complex128{1, -1, 1i, -1i, cmplx.Rect(1, 0.7)},
			want:   true,
		},
		{
			name:   "relative phase outside tolerance",
			a:      qubit.New(vector.New(3, 1)),
			b:      qubit.New(vector.New(3, 1)).RZ(2.4e-5, 0),
			phases: []complex128{1, -1, 1i, -1i, cmplx.Rect(1, 0.7)},
			want:   false,
		},
		{
			name:   "exact quarter turns",
			a:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			b:      qubit.New(vector.New(3, 1)).RZ(1.6e-5, 0),
			phases: []complex128{-1, 1i, -1i},
			tol:    []float64{0},
			want:   true,
		},
	}

	for _, c := range cases {
		for _, phase := range c.phases {
			a := c.a
			b := c.b.Clone().
				Apply(gate.I().Mul(phase))

			if got := a.Equivalent(b, c.tol...); got != c.want {
				t.Errorf("%s: phase=%v, %v.Equivalent(%v, %v) = %v, want %v", c.name, phase, a, b, c.tol, got, c.want)
			}

			if got := b.Equivalent(a, c.tol...); got != c.want {
				t.Errorf("%s: phase=%v, %v.Equivalent(%v, %v) = %v, want %v", c.name, phase, b, a, c.tol, got, c.want)
			}
		}
	}
}

func TestQubit_IsZero(t *testing.T) {
	cases := []struct {
		in   *qubit.Qubit
		tol  []float64
		want bool
	}{
		{
			in:   qubit.New(vector.New(1i, 0)),
			want: true,
		},
		{
			in:   qubit.Plus(),
			want: false,
		},
		{
			in:   qubit.Zeros(2),
			want: false,
		},
		{
			in:   qubit.Zero(),
			want: true,
		},
		{
			in:   qubit.One(),
			want: false,
		},
		{
			in:   qubit.New(vector.New(1i, 1e-3)),
			want: false,
		},
		{
			in:   qubit.New(vector.New(1i, 1e-3)),
			tol:  []float64{1e-3, 0},
			want: true,
		},
	}

	for _, c := range cases {
		if got := c.in.IsZero(c.tol...); got != c.want {
			t.Errorf("%v.IsZero(%v) = %v, want %v", c.in, c.tol, got, c.want)
		}
	}
}

func TestQubit_IsOne(t *testing.T) {
	cases := []struct {
		in   *qubit.Qubit
		want bool
	}{
		{
			in:   qubit.One().Z(0),
			want: true,
		},
		{
			in:   qubit.Plus(),
			want: false,
		},
		{
			in:   qubit.Ones(2),
			want: false,
		},
		{
			in:   qubit.Zero(),
			want: false,
		},
		{
			in:   qubit.One(),
			want: true,
		},
	}

	for _, c := range cases {
		if got := c.in.IsOne(); got != c.want {
			t.Errorf("%v.IsOne() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestQubit_U(t *testing.T) {
	cases := []struct {
		name        string
		in          *qubit.Qubit
		phi, lambda float64
		want        *qubit.Qubit
	}{
		{
			name:   "Hadamard",
			in:     qubit.Zero(),
			phi:    0,
			lambda: math.Pi,
			want:   qubit.Plus(),
		},
		{
			name:   "large phase",
			in:     qubit.Plus(),
			phi:    1e16,
			lambda: 1,
			want:   qubit.Plus().Apply(gate.R(1), gate.RY(math.Pi/2), gate.R(1e16)),
		},
	}

	for _, c := range cases {
		got := c.in.U(math.Pi/2, c.phi, c.lambda, 0)
		if !got.Equal(c.want, 1e-12) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}

		if p := number.Sum(got.Probability()); !epsilon.IsOneF64(p, 1e-12) {
			t.Errorf("%s: total probability=%v, want=1", c.name, p)
		}
	}
}

func TestQubit_MCU(t *testing.T) {
	cases := []struct {
		name        string
		in          *qubit.Qubit
		phi, lambda float64
		want        *qubit.Qubit
	}{
		{
			name:   "controlled Hadamard",
			in:     qubit.From("+0"),
			phi:    0,
			lambda: math.Pi,
			want:   qubit.From("+0").CH(0, 1),
		},
		{
			name:   "large phase",
			in:     qubit.Pluses(2),
			phi:    1e16,
			lambda: 1,
			want: qubit.Pluses(2).Apply(
				gate.CR(1, 2, 0, 1),
				gate.C(gate.RY(math.Pi/2), 2, 0, 1),
				gate.CR(1e16, 2, 0, 1),
			),
		},
	}

	for _, c := range cases {
		got := c.in.MCU(math.Pi/2, c.phi, c.lambda, []int{0}, 1)
		if !got.Equal(c.want, 1e-12) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}

		if p := number.Sum(got.Probability()); !epsilon.IsOneF64(p, 1e-12) {
			t.Errorf("%s: total probability=%v, want=1", c.name, p)
		}
	}
}

func TestQubit_S(t *testing.T) {
	cases := []struct {
		name   string
		in     *qubit.Qubit
		target int
		once   *qubit.Qubit
		twice  *qubit.Qubit
	}{
		{
			name:   "plus state",
			in:     qubit.Plus(),
			target: 0,
			once:   qubit.Plus().Apply(gate.S()),
			twice:  qubit.Plus().Z(0),
		},
		{
			name:   "second qubit",
			in:     qubit.Pluses(2),
			target: 1,
			once:   qubit.Pluses(2).Apply(gate.I().TensorProduct(gate.S())),
			twice:  qubit.Pluses(2).Z(1),
		},
	}

	for _, c := range cases {
		if got := c.in.S(c.target); got != c.in {
			t.Errorf("%s: did not return receiver", c.name)
		}

		if !c.in.Equal(c.once, 0) {
			t.Errorf("%s: after one application: got=%v, want=%v", c.name, c.in, c.once)
		}

		if got := c.in.S(c.target); !got.Equal(c.twice, 0) {
			t.Errorf("%s: after two applications: got=%v, want=%v", c.name, got, c.twice)
		}
	}
}

func TestQubit_CS(t *testing.T) {
	qb := qubit.Pluses(2)
	once := qubit.Pluses(2).Apply(gate.CS(2, 1, 0))
	twice := qubit.Pluses(2).CZ(1, 0)

	if got := qb.CS(1, 0); got != qb {
		t.Errorf("did not return receiver")
	}

	if !qb.Equal(once, 0) {
		t.Errorf("after one application: got=%v, want=%v", qb, once)
	}

	if got := qb.CS(1, 0); !got.Equal(twice, 0) {
		t.Errorf("after two applications: got=%v, want=%v", got, twice)
	}
}

func TestQubit_MCS(t *testing.T) {
	cases := []struct {
		name    string
		in      *qubit.Qubit
		control []int
		target  int
		once    *qubit.Qubit
		twice   *qubit.Qubit
	}{
		{
			name:    "without controls",
			in:      qubit.Plus(),
			control: nil,
			target:  0,
			once:    qubit.Plus().S(0),
			twice:   qubit.Plus().Z(0),
		},
		{
			name:    "two controls",
			in:      qubit.Pluses(3),
			control: []int{2, 0},
			target:  1,
			once:    qubit.Pluses(3).Apply(gate.MCS(3, []int{2, 0}, 1)),
			twice:   qubit.Pluses(3).MCZ([]int{2, 0}, 1),
		},
	}

	for _, c := range cases {
		if got := c.in.MCS(c.control, c.target); got != c.in {
			t.Errorf("%s: did not return receiver", c.name)
		}

		if !c.in.Equal(c.once, 0) {
			t.Errorf("%s: after one application: got=%v, want=%v", c.name, c.in, c.once)
		}

		if got := c.in.MCS(c.control, c.target); !got.Equal(c.twice, 0) {
			t.Errorf("%s: after two applications: got=%v, want=%v", c.name, got, c.twice)
		}
	}
}

func TestNew_normalization(t *testing.T) {
	cases := []struct {
		in   *vector.Vector
		want *vector.Vector
	}{
		{
			in:   vector.New(1, 0),
			want: vector.New(1, 0),
		},
		{
			in:   vector.New(0, 1),
			want: vector.New(0, 1),
		},
		{
			in:   vector.New(4, 5),
			want: vector.New(4, 5).Mul(complex(1/math.Sqrt(41), 0)),
		},
		{
			in:   vector.New(10, 5),
			want: vector.New(2, 1).Mul(complex(1/math.Sqrt(5), 0)),
		},
		{
			in:   vector.New(1e200, 1e200),
			want: vector.New(1/math.Sqrt2, 1/math.Sqrt2),
		},
		{
			in:   vector.New(1e-200, -1e-200),
			want: vector.New(1/math.Sqrt2, -1/math.Sqrt2),
		},
		{
			in:   vector.New(complex(math.MaxFloat64, math.MaxFloat64), 0),
			want: vector.New((1+1i)/math.Sqrt2, 0),
		},
		{
			in:   vector.New(complex(math.SmallestNonzeroFloat64, 0), complex(0, math.SmallestNonzeroFloat64)),
			want: vector.New(1/math.Sqrt2, 1i/math.Sqrt2),
		},
	}

	for _, c := range cases {
		got := qubit.New(c.in)
		if !vector.New(got.Amplitude()...).Equal(c.want, 1e-14) {
			t.Errorf("in=%v: got=%v, want=%v", c.in, got, c.want)
		}

		if sum := number.Sum(got.Probability()); !epsilon.IsOneF64(sum, 1e-14) {
			t.Errorf("in=%v: probability sum=%v, want=1", c.in, sum)
		}
	}
}

func TestQubit_Measure(t *testing.T) {
	type want struct {
		Outcomes []*qubit.Qubit
		States   []*qubit.Qubit
	}

	cases := []struct {
		name   string
		in     *qubit.Qubit
		random []float64
		want   want
	}{
		{
			name:   "successive measurements",
			in:     qubit.Pluses(3),
			random: []float64{0.25, 0.75, 0.25},
			want: want{
				Outcomes: []*qubit.Qubit{
					qubit.Zero(),
					qubit.One(),
					qubit.Zero(),
				},
				States: []*qubit.Qubit{
					qubit.From("0++"),
					qubit.From("01+"),
					qubit.From("010"),
				},
			},
		},
		{
			name:   "certain zero near upper bound",
			in:     qubit.New(vector.New(1, 1, 0, 0)),
			random: []float64{math.Nextafter(1, 0)},
			want: want{
				Outcomes: []*qubit.Qubit{qubit.Zero()},
				States:   []*qubit.Qubit{qubit.From("0+")},
			},
		},
		{
			name:   "certain one at lower bound",
			in:     qubit.New(vector.New(0, 0, 1, 1)),
			random: []float64{0},
			want: want{
				Outcomes: []*qubit.Qubit{qubit.One()},
				States:   []*qubit.Qubit{qubit.From("1+")},
			},
		},
		{
			name:   "small nonzero probability",
			in:     qubit.New(vector.New(1, 0, 1e-7, 0)),
			random: []float64{math.Nextafter(1, 0)},
			want: want{
				Outcomes: []*qubit.Qubit{qubit.One()},
				States:   []*qubit.Qubit{qubit.From("10")},
			},
		},
	}

	for _, c := range cases {
		for i, r := range c.random {
			c.in.SetRand(func() float64 { return r })
			if got := c.in.Measure(i); !got.Equal(c.want.Outcomes[i]) {
				t.Errorf("%s: measure(%d)=%v, want=%v", c.name, i, got, c.want.Outcomes[i])
			}

			if !c.in.Equal(c.want.States[i]) {
				t.Errorf("%s: after measure(%d) got=%v, want=%v", c.name, i, c.in, c.want.States[i])
			}
		}
	}
}

func TestQubit_MC(t *testing.T) {
	cases := []struct {
		name    string
		in      *qubit.Qubit
		g       *matrix.Matrix
		control []int
		target  []int
		want    *qubit.Qubit
	}{
		{
			name:    "controlled X",
			in:      qubit.From("10"),
			g:       gate.X(),
			control: []int{0},
			target:  []int{1},
			want:    qubit.From("11"),
		},
		{
			name:    "CX with inactive control",
			in:      qubit.From("010"),
			g:       gate.CX(2, 0, 1),
			control: []int{0},
			target:  []int{1, 2},
			want:    qubit.From("010"),
		},
		{
			name:    "CX with active control",
			in:      qubit.From("110"),
			g:       gate.CX(2, 0, 1),
			control: []int{0},
			target:  []int{1, 2},
			want:    qubit.From("111"),
		},
		{
			name:    "CX with reversed targets",
			in:      qubit.From("110"),
			g:       gate.CX(2, 0, 1),
			control: []int{0},
			target:  []int{2, 1},
			want:    qubit.From("110"),
		},
	}

	for _, c := range cases {
		if got := c.in.MC(c.g, c.control, c.target); !got.Equal(c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestQubit_Apply_MC(t *testing.T) {
	cases := []struct {
		name string
		in   *qubit.Qubit
		g    *matrix.Matrix
		want *qubit.Qubit
	}{
		{
			name: "controlled X",
			in:   qubit.From("10"),
			g:    gate.MC(gate.X(), 2, []int{0}, []int{1}),
			want: qubit.From("11"),
		},
		{
			name: "CX with inactive control",
			in:   qubit.From("010"),
			g:    gate.MC(gate.CX(2, 0, 1), 3, []int{0}, []int{1, 2}),
			want: qubit.From("010"),
		},
		{
			name: "CX with active control",
			in:   qubit.From("110"),
			g:    gate.MC(gate.CX(2, 0, 1), 3, []int{0}, []int{1, 2}),
			want: qubit.From("111"),
		},
		{
			name: "CX with reversed targets",
			in:   qubit.From("110"),
			g:    gate.MC(gate.CX(2, 0, 1), 3, []int{0}, []int{2, 1}),
			want: qubit.From("110"),
		},
	}

	for _, c := range cases {
		if got := c.in.Apply(c.g); !got.Equal(c.want) {
			t.Errorf("%s: got=%v, want=%v", c.name, got, c.want)
		}
	}
}

func TestQubit_Clone(t *testing.T) {
	in := qubit.Pluses(2)
	got := in.Clone()
	if !got.Equal(in) {
		t.Fatalf("Clone() = %v, want %v", got, in)
	}

	got.Z(0)
	if want := qubit.Pluses(2); !in.Equal(want) {
		t.Errorf("after applying Z to Clone(), original = %v, want %v", in, want)
	}
}

func TestQubit_BinaryString(t *testing.T) {
	cases := []struct {
		in   *qubit.Qubit
		want string
	}{
		{
			in:   qubit.Zeros(3),
			want: "000",
		},
		{
			in:   qubit.Ones(3),
			want: "111",
		},
	}

	for _, c := range cases {
		if got := c.in.BinaryString(); got != c.want {
			t.Errorf("%v.BinaryString() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestQubit_String(t *testing.T) {
	cases := []struct {
		in   *qubit.Qubit
		want string
	}{
		{
			in:   qubit.Zeros(2),
			want: "[(1+0i) (0+0i) (0+0i) (0+0i)]",
		},
		{
			in:   qubit.Ones(2),
			want: "[(0+0i) (0+0i) (0+0i) (1+0i)]",
		},
	}

	for _, c := range cases {
		if got := c.in.String(); got != c.want {
			t.Errorf("%v.String() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestTensorProduct(t *testing.T) {
	cases := []struct {
		in   []*qubit.Qubit
		want *qubit.Qubit
	}{
		{
			in:   []*qubit.Qubit{},
			want: qubit.Zeros(0),
		},
		{
			in: []*qubit.Qubit{
				qubit.One(),
				qubit.One(),
				qubit.One(),
			},
			want: qubit.Ones(3),
		},
		{
			in: []*qubit.Qubit{
				qubit.Plus(),
				qubit.Plus(),
				qubit.Plus(),
			},
			want: qubit.Pluses(3),
		},
	}

	for _, c := range cases {
		before := make([]*qubit.Qubit, len(c.in))
		for i, qb := range c.in {
			before[i] = qb.Clone()
		}

		got := qubit.TensorProduct(c.in...)
		if !got.Equal(c.want) {
			t.Errorf("qubit.TensorProduct(%v) = %v, want %v", before, got, c.want)
		}

		if got.NumQubits() != c.want.NumQubits() {
			t.Errorf("qubit.TensorProduct(%v).NumQubits() = %d, want %d", before, got.NumQubits(), c.want.NumQubits())
		}

		for i, qb := range c.in {
			if !qb.Equal(before[i]) {
				t.Errorf("qubit.TensorProduct changed input %d from %v to %v", i, before[i], qb)
			}
		}
	}
}
