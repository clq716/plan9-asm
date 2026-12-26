//go:build plan9_record

package swizzle

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: bgra4},
}
