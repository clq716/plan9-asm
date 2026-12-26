//go:build plan9_record

package sha3

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: keccakF1600},
}

func portRefs(b *testing.B, a *[25]uint64) {}
