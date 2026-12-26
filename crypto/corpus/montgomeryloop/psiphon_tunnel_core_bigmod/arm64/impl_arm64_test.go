package bigmod

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: montgomeryLoop},
}
