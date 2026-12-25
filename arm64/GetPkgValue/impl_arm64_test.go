package globalvar

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: GetPkgValue},
}
