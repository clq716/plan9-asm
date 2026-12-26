//go:build plan9_record

package curve25519

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: ladderstep},
}
