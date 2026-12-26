//go:build linux && (plan9_record)

package runtime

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: sysSigaction},
}
