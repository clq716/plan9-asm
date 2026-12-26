//go:build plan9_record

package sha512

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: block},
}
