//go:build plan9_record

package p434

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: cswapP434},
}
