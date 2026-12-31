package eigen_test

import (
	"fmt"

	"github.com/itsubaki/q/math/eigen"
)

func ExampleJacobiOption() {
	opts := eigen.DefaultJacobiOptions()
	for _, opt := range []eigen.JacobiOption{
		eigen.WithSweeps(200),
		eigen.WithTolerances(1e-10, 1e-12),
	} {
		opt(&opts)
	}

	fmt.Println(opts.Sweeps)
	fmt.Println(opts.ATol)
	fmt.Println(opts.RTol)

	// Output:
	// 200
	// 1e-10
	// 1e-12
}
