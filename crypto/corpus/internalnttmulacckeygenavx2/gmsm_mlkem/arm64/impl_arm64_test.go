package mlkem

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: internalNTTMulAccKeyGenNEON},
}
