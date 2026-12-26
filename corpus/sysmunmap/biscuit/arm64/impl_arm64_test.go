//go:build linux

package target

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: sysMunmap},
}
