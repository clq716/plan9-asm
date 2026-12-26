//go:build plan9_record

package add

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: AsmAddSlice__todo},
}
