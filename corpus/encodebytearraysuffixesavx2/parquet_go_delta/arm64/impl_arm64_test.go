package delta

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon+sve", Need: "sve", Fn: encodeByteArraySuffixesSVE},
}
