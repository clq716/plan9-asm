//go:build plan9_record

package swizzle

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "ssse3", Need: "ssse3", Fn: bgra16},
}
