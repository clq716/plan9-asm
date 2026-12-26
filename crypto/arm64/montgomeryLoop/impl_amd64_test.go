package bigmod

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: montgomeryLoop},
}
