package vector_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/itsubaki/q/math/matrix"
	"github.com/itsubaki/q/math/vector"
)

func BenchmarkApplyN12(b *testing.B) {
	n := 12
	v := vector.TensorProductN(vector.New(1, 2), n)
	x := matrix.TensorProductN(matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	), n)

	b.ResetTimer()
	for range b.N {
		v.Apply(x)
	}
}

func BenchmarkApplyConcurrencyN12(b *testing.B) {
	apply := func(v *vector.Vector, m *matrix.Matrix) *vector.Vector {
		p, q := m.Dim()

		wg := sync.WaitGroup{}
		data := make([]complex128, p)
		for i := range p {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()

				row := m.Row(i)
				for j := range q {
					data[i] += row[j] * v.Data[j]
				}
			}(i)
		}

		wg.Wait()
		return &vector.Vector{
			Data: data,
		}
	}

	n := 12
	v := vector.TensorProductN(vector.New(1, 2), n)
	x := matrix.TensorProductN(matrix.New(
		[]complex128{0, 1},
		[]complex128{1, 0},
	), n)

	b.ResetTimer()
	for range b.N {
		apply(v, x)
	}
}

func ExampleZero() {
	v := vector.Zero(3)
	fmt.Println(v)

	// Output:
	// [(0+0i) (0+0i) (0+0i)]
}

func ExampleNew() {
	v := vector.New(1, 0)
	fmt.Println(v)

	// Output:
	// [(1+0i) (0+0i)]
}

func ExampleTensorProductN() {
	v := vector.New(1, 0)
	vv := vector.TensorProductN(v, 2)
	fmt.Println(vv)

	// Output:
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleVector_Apply() {
	v := vector.New(1, 2)
	fmt.Println(v)

	m := matrix.New(
		[]complex128{1, 2},
		[]complex128{1, 3},
	)

	vv := v.Apply(m)
	fmt.Println(vv)

	// Output:
	// [(1+0i) (2+0i)]
	// [(5+0i) (7+0i)]
}

func ExampleVector_InnerProduct() {
	v := vector.New(1, 0)
	vv := v.InnerProduct(v)
	fmt.Println(vv)

	// Output:
	// (1+0i)
}

func ExampleVector_OuterProduct() {
	v := vector.New(1, 0)
	vv := v.OuterProduct(v)

	for _, r := range vv.Seq2() {
		fmt.Println(r)
	}

	// Output:
	// [(1+0i) (0+0i)]
	// [(0+0i) (0+0i)]
}

func ExampleVector_TensorProduct() {
	v := vector.New(1, 0)
	vv := v.TensorProduct(v)
	fmt.Println(vv)

	// Output:
	// [(1+0i) (0+0i) (0+0i) (0+0i)]
}

func ExampleVector_Real() {
	v := vector.New(1+2i, 3+4i)
	for _, r := range v.Real() {
		fmt.Println(r)
	}

	// Output:
	// 1
	// 3
}

func ExampleVector_Imag() {
	v := vector.New(1+2i, 3+4i)
	for _, r := range v.Imag() {
		fmt.Println(r)
	}

	// Output:
	// 2
	// 4
}

func TestVector_Mul(t *testing.T) {
	cases := []struct {
		v    *vector.Vector
		c    complex128
		want *vector.Vector
	}{
		{
			v:    vector.New(1, 2, 3, 4, 5),
			c:    3,
			want: vector.New(3, 6, 9, 12, 15),
		},
	}

	for _, c := range cases {
		if got := c.v.Mul(c.c); !got.Equal(c.want) {
			t.Errorf("%v.Mul(%v) = %v, want %v", c.v, c.c, got, c.want)
		}
	}
}

func TestVector_Clone(t *testing.T) {
	in := vector.New(1, 2, 3, 4, 5, 6)
	got := in.Clone()
	if !got.Equal(in) {
		t.Fatalf("Clone() = %v, want %v", got, in)
	}

	got.Data[0] = 42
	if in.Data[0] != 1 {
		t.Errorf("after modifying Clone(), original Data[0] = %v, want 1", in.Data[0])
	}
}

func TestTensorProductN(t *testing.T) {
	cases := []struct {
		in   *vector.Vector
		n    []int
		want *vector.Vector
	}{
		{
			in:   vector.New(1, 2, 3, 4, 5, 6),
			want: vector.New(1, 2, 3, 4, 5, 6),
		},
		{
			in:   vector.New(2, 3),
			n:    []int{0},
			want: vector.New(1),
		},
	}

	for _, c := range cases {
		if got := vector.TensorProductN(c.in, c.n...); !got.Equal(c.want) {
			t.Errorf("n=%v, got=%v, want=%v", c.n, got, c.want)
		}
	}
}

func TestVector_Equal(t *testing.T) {
	cases := []struct {
		v0   *vector.Vector
		v1   *vector.Vector
		want bool
	}{
		{
			v0:   vector.New(1, 2),
			v1:   vector.New(1, 2),
			want: true,
		},
		{
			v0:   vector.New(1, 2),
			v1:   vector.New(3, 4),
			want: false,
		},
		{
			v0:   vector.New(1, 2, 3, 4, 5, 6),
			v1:   vector.New(1, 2),
			want: false,
		},
	}

	for _, c := range cases {
		if got := c.v0.Equal(c.v1); got != c.want {
			t.Errorf("%v.Equal(%v) = %v, want %v", c.v0, c.v1, got, c.want)
		}
	}
}
