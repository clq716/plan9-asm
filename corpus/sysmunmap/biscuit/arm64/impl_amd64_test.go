//go:build linux && (plan9_record)

package target

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: sysMunmap},
}
