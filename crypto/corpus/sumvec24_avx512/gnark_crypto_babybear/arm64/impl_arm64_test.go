package babybear

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: sumVec24NEON},
}
