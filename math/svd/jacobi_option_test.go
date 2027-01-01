package svd_test

import (
	"fmt"

	"github.com/itsubaki/q/math/svd"
)

func ExampleJacobiOption() {
	opts := svd.DefaultJacobiOptions()
	for _, opt := range []svd.JacobiOption{
		svd.WithSweeps(200),
		svd.WithTolerances(1e-10, 1e-12),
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
