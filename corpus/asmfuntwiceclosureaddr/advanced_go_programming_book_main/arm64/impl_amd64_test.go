//go:build plan9_record

package main

import "plan9asm/internal/golden"

// Declared in the original's test files.

func asmFunTwiceClosureBody() { bodyCalls++ }

var bodyCalls int

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: asmFunTwiceClosureAddr},
}
