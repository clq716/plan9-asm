package mldsa

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimdrdm", Fn: nttMulAccNEON},
}
