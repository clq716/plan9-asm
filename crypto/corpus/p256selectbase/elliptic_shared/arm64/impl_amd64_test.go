//go:build plan9_record

package elliptic

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: p256SelectBase},
}
