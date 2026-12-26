//go:build plan9_record

package poly1305

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: poly1305},
}
