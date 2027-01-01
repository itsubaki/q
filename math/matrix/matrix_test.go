package matrix_test

import (
	"fmt"
	"testing"

	"github.com/itsubaki/q/math/matrix"
)

func BenchmarkApplyN8(b *testing.B) {
	n := 8
	x := matrix.TensorProductN(matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	), n)

	b.ResetTimer()
	for range b.N {
		x.Apply(x)
	}
}

func BenchmarkDaggerN8(b *testing.B) {
	n := 8
	m := matrix.TensorProductN(matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	), n)

	b.ResetTimer()
	for range b.N {
		m.Dagger()
	}
}

func BenchmarkTensorProductN8(b *testing.B) {
	n := 8
	m := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	for range b.N {
		matrix.TensorProductN(m, n)
	}
}

func ExampleZero() {
	fmt.Println(matrix.Zero(0, 0).Data)
	fmt.Println(matrix.Zero(1, 1).Data)
	fmt.Println(matrix.Zero(2, 2).Data)

	// Output:
	// []
	// [(0+0i)]
	// [(0+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleDiag() {
	d := matrix.Diag([]float64{-1, 2})
	for _, row := range d.Seq2() {
		fmt.Println(row)
	}

	// Output:
	// [(-1+0i) (0+0i)]
	// [(0+0i) (2+0i)]
}

func ExampleMatrix_Seq2() {
	m := matrix.New(
		[]complex128{1, 1},
		[]complex128{2, 2},
		[]complex128{3, 3},
	)

	for i, r := range m.Seq2() {
		fmt.Println(r)

		if i == 1 {
			break
		}
	}

	// Output:
	// [(1+0i) (1+0i)]
	// [(2+0i) (2+0i)]
}

func ExampleMatrix_Real() {
	m := matrix.New(
		[]complex128{1 + 1i, 2 + 3i},
		[]complex128{4 + 5i, 6 + 7i},
	)

	for _, r := range m.Real() {
		fmt.Println(r)
	}

	// Output:
	// [1 2]
	// [4 6]
}

func ExampleMatrix_Imag() {
	m := matrix.New(
		[]complex128{1 + 1i, 2 + 3i},
		[]complex128{4 + 5i, 6 + 7i},
	)

	for _, r := range m.Imag() {
		fmt.Println(r)
	}

	// Output:
	// [1 3]
	// [5 7]
}

func ExampleMatrix_Clone() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	fmt.Println(m.Equal(m.Clone()))

	// Output:
	// true
}

func ExampleMatrix_Mul() {
	m := matrix.New(
		[]complex128{0, 1 + 1i},
		[]complex128{1 + 1i, 0},
	)

	for _, r := range m.Mul(3i).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (-3+3i)]
	// [(-3+3i) (0+0i)]
}

func ExampleMatrix_AddAt() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	m.AddAt(1, 0, 3)
	for _, r := range m.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (2+0i)]
	// [(6+0i) (4+0i)]
}

func ExampleMatrix_SubAt() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	m.SubAt(1, 0, 3)
	for _, r := range m.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (2+0i)]
	// [(0+0i) (4+0i)]
}

func ExampleMatrix_MulAt() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	m.MulAt(1, 0, 3)
	for _, r := range m.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (2+0i)]
	// [(9+0i) (4+0i)]
}

func ExampleMatrix_DivAt() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	m.DivAt(1, 0, 3)
	for _, r := range m.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (2+0i)]
	// [(1+0i) (4+0i)]
}

func ExampleMatrix_Fdiag() {
	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{3, 4},
	)

	m.Fdiag(func(v complex128) complex128 { return v * 2 })
	for _, r := range m.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(2+0i) (2+0i)]
	// [(3+0i) (8+0i)]
}

func ExampleMatrix_Apply() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	fmt.Println("x:")
	for _, r := range x.Seq2() {
		fmt.Println(r)
	}

	fmt.Println("xx:")
	for _, r := range x.Apply(x).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// x:
	// [(0+0i) (1+0i)]
	// [(1+0i) (0+0i)]
	// xx:
	// [(1+0i) (0+0i)]
	// [(0+0i) (1+0i)]
}

func ExampleMatrix_Transpose() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{2, 0},
		[]complex128{1, 3},
	)

	for _, r := range x.Transpose().Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (2+0i) (1+0i)]
	// [(1+0i) (0+0i) (3+0i)]
}

func ExampleTensorProduct() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	for _, r := range matrix.TensorProduct(x, x).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleTensorProductN() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	for _, r := range matrix.TensorProductN(x, 2).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleApply() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	for _, r := range matrix.Apply(x, x).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i)]
	// [(0+0i) (1+0i)]
}

func ExampleApply_xy() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	y := matrix.New(
		[]complex128{0, -1 * complex(0, 1)},
		[]complex128{complex(0, 1), 0},
	)

	// x.Apply(y) is yx
	for _, r := range x.Apply(y).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(0-1i) (0+0i)]
	// [(0+0i) (0+1i)]
}

func ExampleApplyN() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	for _, r := range matrix.ApplyN(x, 2).Seq2() {
		fmt.Println(r)
	}

	for _, r := range matrix.ApplyN(x, 0).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i)]
	// [(0+0i) (1+0i)]
	// [(1+0i) (0+0i)]
	// [(0+0i) (1+0i)]
}

func ExampleMatrix_TensorProduct() {
	x := matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	)

	fmt.Println("x:")
	for _, r := range x.Seq2() {
		fmt.Println(r)
	}

	fmt.Println("xx:")
	for _, r := range x.TensorProduct(x).Seq2() {
		fmt.Println(r)
	}

	// Output:
	// x:
	// [(0+0i) (1+0i)]
	// [(1+0i) (0+0i)]
	// xx:
	// [(0+0i) (0+0i) (0+0i) (1+0i)]
	// [(0+0i) (0+0i) (1+0i) (0+0i)]
	// [(0+0i) (1+0i) (0+0i) (0+0i)]
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func TestDiag(t *testing.T) {
	cases := []struct {
		in   []float64
		want *matrix.Matrix
	}{
		{
			in:   nil,
			want: matrix.Zero(0, 0),
		},
		{
			in:   []float64{2},
			want: matrix.New([]complex128{2}),
		},
		{
			in: []float64{3, 0, -0.5},
			want: matrix.New(
				[]complex128{3, 0, 0},
				[]complex128{0, 0, 0},
				[]complex128{0, 0, -0.5},
			),
		},
	}

	for _, c := range cases {
		got := matrix.Diag(c.in)
		if !got.Equal(c.want, 0) {
			t.Errorf("Diag(%v): got %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_Row(t *testing.T) {
	cases := []struct {
		name string
		m    *matrix.Matrix
		i    int
		want complex128
	}{
		{
			name: "first row",
			m:    matrix.Identity(2),
			i:    0,
			want: 0,
		},
		{
			name: "middle row of a rectangular matrix",
			m: matrix.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
				[]complex128{5 + 6i, 7},
			),
			i:    1,
			want: 5 + 6i,
		},
	}

	for _, c := range cases {
		re, im := c.m.Real(), c.m.Imag()

		extended := append(c.m.Row(c.i), 42)
		re[c.i] = append(re[c.i], 42)
		im[c.i] = append(im[c.i], 42)

		if got := c.m.At(c.i+1, 0); got != c.want {
			t.Errorf("%s: after extending Row to %v, next row starts with %v, want=%v", c.name, extended, got, c.want)
		}

		if got := re[c.i+1][0]; got != real(c.want) {
			t.Errorf("%s: Real next row starts with %v, want=%v", c.name, got, real(c.want))
		}

		if got := im[c.i+1][0]; got != imag(c.want) {
			t.Errorf("%s: Imag next row starts with %v, want=%v", c.name, got, imag(c.want))
		}
	}
}

func TestMatrix_Swap(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			in: matrix.New(
				[]complex128{1, 2, 3},
				[]complex128{4, 5, 6},
			),
			want: matrix.New(
				[]complex128{4, 5, 6},
				[]complex128{1, 2, 3},
			),
		},
	}

	for _, c := range cases {
		got := c.in.Swap(0, 1)
		if !got.Equal(c.want) {
			t.Errorf("Swap(0, 1) = %v, want %v", got, c.want)
		}
	}
}

func TestMatrix_Trace(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want complex128
	}{
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: 0,
		},
		{
			in: matrix.New(
				[]complex128{2, 1},
				[]complex128{1, 4},
			),
			want: 6,
		},
		{
			in: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			want: 7 + 8i,
		},
	}

	for _, c := range cases {
		if got := c.in.Trace(); got != c.want {
			t.Errorf("%v.Trace() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_Dagger(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			in: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			want: matrix.New(
				[]complex128{1 - 1i, 4 - 5i},
				[]complex128{2 - 3i, 6 - 7i},
			),
		},
		{
			in: matrix.New(
				[]complex128{1 + 2i},
				[]complex128{3 - 4i},
			),
			want: matrix.New(
				[]complex128{1 - 2i, 3 + 4i},
			),
		},
		{
			in: matrix.New(
				[]complex128{1 + 2i, 3 - 4i},
			),
			want: matrix.New(
				[]complex128{1 - 2i},
				[]complex128{3 + 4i},
			),
		},
	}

	for _, c := range cases {
		if got := c.in.Dagger(); !got.Equal(c.want) {
			t.Errorf("%v.Dagger() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_EqualDim(t *testing.T) {
	cases := []struct {
		a, b *matrix.Matrix
		want bool
	}{
		{
			a:    matrix.Zero(2, 2),
			b:    matrix.Identity(2),
			want: true,
		},
		{
			a:    matrix.Zero(2, 3),
			b:    matrix.Zero(2, 3),
			want: true,
		},
		{
			a:    matrix.Zero(2, 3),
			b:    matrix.Zero(3, 3),
			want: false,
		},
		{
			a:    matrix.Zero(2, 3),
			b:    matrix.Zero(2, 2),
			want: false,
		},
		{
			a:    matrix.Zero(2, 3),
			b:    matrix.Zero(3, 2),
			want: false,
		},
	}

	for i, c := range cases {
		if got := c.a.EqualDim(c.b); got != c.want {
			t.Errorf("case %d: EqualDim got=%v, want=%v", i, got, c.want)
		}
	}
}

func TestMatrix_Equal(t *testing.T) {
	cases := []struct {
		m0, m1 *matrix.Matrix
		want   bool
	}{
		{
			m0: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			m1: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			want: true,
		},
		{
			m0: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			m1: matrix.New(
				[]complex128{10 + 10i, 20 + 30i},
				[]complex128{40 + 50i, 60 + 70i},
			),
			want: false,
		},
		{
			m0: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
			),
			m1: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			want: false,
		},
		{
			m0: matrix.New(
				[]complex128{1 + 1i},
				[]complex128{4 + 5i},
			),
			m1: matrix.New(
				[]complex128{1 + 1i, 2 + 3i},
				[]complex128{4 + 5i, 6 + 7i},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.m0.Equal(c.m1); got != c.want {
			t.Errorf("%v.Equal(%v) = %v, want %v", c.m0, c.m1, got, c.want)
		}
	}
}

func TestMatrix_IsIdentity(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, 1},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
		{
			in: matrix.New(
				[]complex128{1, 0, 0},
				[]complex128{0, 1, 0},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsIdentity(); got != c.want {
			t.Errorf("%v.IsIdentity() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_IsSquare(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 2, 3},
				[]complex128{4, 5, 6},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsSquare(); got != c.want {
			t.Errorf("%v.IsSquare() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_IsHermitian(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, -1},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
		{
			in: matrix.New(
				[]complex128{1, 2, 3},
				[]complex128{4, 5, 6},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsHermitian(); got != c.want {
			t.Errorf("%v.IsHermitian() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_IsUnitary(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, -1},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
		{
			in: matrix.New(
				[]complex128{1, 2, 3},
				[]complex128{4, 5, 6},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsUnitary(); got != c.want {
			t.Errorf("%v.IsUnitary() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMatrix_IsDiagonal(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		want bool
	}{
		{
			in: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, 1},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 0, 0},
				[]complex128{0, 1, 0},
			),
			want: true,
		},
		{
			in: matrix.New(
				[]complex128{1, 2},
				[]complex128{3, 4},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.in.IsDiagonal(); got != c.want {
			t.Errorf("%v.IsDiagonal() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestTensorProductN(t *testing.T) {
	cases := []struct {
		in   *matrix.Matrix
		n    []int
		want *matrix.Matrix
	}{
		{
			in: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
		},
		{
			in:   matrix.Identity(2),
			n:    []int{0},
			want: matrix.Identity(1),
		},
	}

	for _, c := range cases {
		if got := matrix.TensorProductN(c.in, c.n...); !got.Equal(c.want) {
			t.Errorf("n=%v, got=%v, want=%v", c.n, got, c.want)
		}
	}
}

func TestCommutator(t *testing.T) {
	cases := []struct {
		x, y *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			x: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			y: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: matrix.New(
				[]complex128{2i, 0},
				[]complex128{0, -2i},
			),
		},
	}

	for _, c := range cases {
		if got := matrix.Commutator(c.x, c.y); !got.Equal(c.want) {
			t.Errorf("matrix.Commutator(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestAntiCommutator(t *testing.T) {
	cases := []struct {
		x, y *matrix.Matrix
		want *matrix.Matrix
	}{
		{
			x: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			y: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: matrix.Zero(2, 2),
		},
	}

	for _, c := range cases {
		if got := matrix.AntiCommutator(c.x, c.y); !got.Equal(c.want) {
			t.Errorf("matrix.AntiCommutator(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestCommutes(t *testing.T) {
	cases := []struct {
		a, b *matrix.Matrix
		want bool
	}{
		{
			a: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			b: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: false,
		},
		{
			a: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, 1},
			),
			b: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: true,
		},
		{
			a: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			b: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: true,
		},
	}

	for _, c := range cases {
		if got := matrix.Commutes(c.a, c.b); got != c.want {
			t.Errorf("matrix.Commutes(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestAntiCommutes(t *testing.T) {
	cases := []struct {
		a, b *matrix.Matrix
		want bool
	}{
		{
			a: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			b: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: true,
		},
		{
			a: matrix.New(
				[]complex128{1, 0},
				[]complex128{0, 1},
			),
			b: matrix.New(
				[]complex128{0, -1i},
				[]complex128{1i, 0},
			),
			want: false,
		},
		{
			a: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			b: matrix.New(
				[]complex128{0, 1},
				[]complex128{1, 0},
			),
			want: false,
		},
	}

	for _, c := range cases {
		if got := matrix.AntiCommutes(c.a, c.b); got != c.want {
			t.Errorf("matrix.AntiCommutes(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
