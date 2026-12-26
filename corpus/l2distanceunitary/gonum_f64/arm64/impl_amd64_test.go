//go:build plan9_record

package f64

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: L2DistanceUnitary},
}
