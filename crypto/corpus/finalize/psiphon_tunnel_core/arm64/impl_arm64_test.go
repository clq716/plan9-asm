package siphash

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: finalize},
}
