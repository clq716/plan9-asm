//go:build plan9_record

package globalvar

import "plan9asm/internal/golden"

// Declared in the original's test files.

var gopkgValue = 42

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: GetPkgValue},
}
