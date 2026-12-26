//go:build plan9_record

package asm

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx+fma", Need: "avx fma", Fn: L2},
}
