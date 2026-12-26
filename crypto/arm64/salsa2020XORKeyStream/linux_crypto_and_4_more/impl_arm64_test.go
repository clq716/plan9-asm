package salsa

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: salsa2020XORKeyStream},
}
