//go:build plan9_record

package loop

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: AsmLoopAdd},
}
