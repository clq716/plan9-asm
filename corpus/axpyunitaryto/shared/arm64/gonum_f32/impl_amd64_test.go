//go:build plan9_record

package f32

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: AxpyUnitaryTo},
}
