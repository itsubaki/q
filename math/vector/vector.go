package vector

import (
	"fmt"
	"math/cmplx"

	"github.com/itsubaki/q/math/epsilon"
	"github.com/itsubaki/q/math/matrix"
)

// Vector represents a vector of complex128 values.
type Vector struct {
	Data []complex128
}

// New returns a new vector of complex128 values.
func New(z ...complex128) *Vector {
	return &Vector{
		Data: z,
	}
}

// Zero returns a vector of length n with all elements zero.
func Zero(n int) *Vector {
	return &Vector{
		Data: make([]complex128, n),
	}
}

// Clone returns a copy of v.
func (v *Vector) Clone() *Vector {
	data := make([]complex128, len(v.Data))
	copy(data, v.Data)
	return &Vector{
		Data: data,
	}
}

// Dual returns the dual vector of v.
func (v *Vector) Dual() *Vector {
	data := make([]complex128, len(v.Data))
	for i := range v.Data {
		data[i] = cmplx.Conj(v.Data[i])
	}

	return &Vector{
		Data: data,
	}
}

// Mul returns z * v.
func (v *Vector) Mul(z complex128) *Vector {
	data := make([]complex128, len(v.Data))
	for i := range v.Data {
		data[i] = z * v.Data[i]
	}

	return &Vector{
		Data: data,
	}
}

// TensorProduct returns the tensor product of v and w.
func (v *Vector) TensorProduct(w *Vector) *Vector {
	p, q := len(v.Data), len(w.Data)

	data := make([]complex128, p*q)
	for i := range p {
		for j := range q {
			data[i*q+j] = v.Data[i] * w.Data[j]
		}
	}

	return &Vector{
		Data: data,
	}
}

// InnerProduct returns the inner product of v and w.
func (v *Vector) InnerProduct(w *Vector) complex128 {
	dual := w.Dual()

	var z complex128
	for i := range v.Data {
		z = z + v.Data[i]*dual.Data[i]
	}

	return z
}

// OuterProduct returns the outer product of v and w.
func (v *Vector) OuterProduct(w *Vector) *matrix.Matrix {
	rows, cols := len(v.Data), len(w.Data)
	dual := w.Dual()

	data := make([]complex128, rows*cols)
	for i := range v.Data {
		for j := range dual.Data {
			data[i*cols+j] = v.Data[i] * dual.Data[j]
		}
	}

	return &matrix.Matrix{
		Rows: rows,
		Cols: cols,
		Data: data,
	}
}

// Apply returns a matrix product of v and m.
// v.Apply(X) -> X|v>
func (v *Vector) Apply(m *matrix.Matrix) *Vector {
	p, q := m.Dim()

	data := make([]complex128, p)
	for i := range p {
		row := m.Row(i)
		for j := range q {
			data[i] += row[j] * v.Data[j]
		}
	}

	return &Vector{
		Data: data,
	}
}

// Equal returns true if v and w are equal.
func (v *Vector) Equal(w *Vector, tol ...float64) bool {
	if len(v.Data) != len(w.Data) {
		return false
	}

	for i := range v.Data {
		if !epsilon.IsClose(v.Data[i], w.Data[i], tol...) {
			return false
		}
	}

	return true
}

// Real returns a slice of real part.
func (v *Vector) Real() []float64 {
	data := make([]float64, len(v.Data))
	for i := range v.Data {
		data[i] = real(v.Data[i])
	}

	return data
}

// Imag returns a slice of imaginary part.
func (v *Vector) Imag() []float64 {
	data := make([]float64, len(v.Data))
	for i := range v.Data {
		data[i] = imag(v.Data[i])
	}

	return data
}

// String returns the string representation of v.
func (v *Vector) String() string {
	return fmt.Sprintf("%v", v.Data)
}

// TensorProductN returns the n-fold tensor product of v with itself.
// If n is omitted, it returns v. If n is zero, it returns the vector [1].
func TensorProductN(v *Vector, n ...int) *Vector {
	if len(n) < 1 {
		return v
	}

	if n[0] == 0 {
		return New(1)
	}

	list := make([]*Vector, n[0])
	for i := range n[0] {
		list[i] = v
	}

	out := list[0]
	for i := 1; i < len(list); i++ {
		out = out.TensorProduct(list[i])
	}

	return out
}
