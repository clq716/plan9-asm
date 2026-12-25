package asm

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx+fma", Need: "avx fma", Fn: L2},
}
