package field4x64

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: squareReduce},
}
