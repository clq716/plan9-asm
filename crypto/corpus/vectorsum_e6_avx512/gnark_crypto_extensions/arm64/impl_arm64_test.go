package extensions

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: vectorSum_E6NEON},
}
