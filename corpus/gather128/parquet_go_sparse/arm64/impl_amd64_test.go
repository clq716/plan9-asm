//go:build plan9_record

package sparse

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: gather128},
}
