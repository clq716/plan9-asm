package farm

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: Fingerprint64},
}
