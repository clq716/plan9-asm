//go:build plan9_record

// Origin: the tables from solana-foundation/solana-go, base58/avx2_amd64.go and tables.go (Apache-2.0).

package base58

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: decode64AVX2},
}
