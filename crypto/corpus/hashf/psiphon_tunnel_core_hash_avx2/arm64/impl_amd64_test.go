//go:build plan9_record

package hash_avx2

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: HashF},
}
