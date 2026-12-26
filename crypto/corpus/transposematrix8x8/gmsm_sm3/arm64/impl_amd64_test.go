//go:build plan9_record

package sm3

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: transposeMatrix8x8},
}
