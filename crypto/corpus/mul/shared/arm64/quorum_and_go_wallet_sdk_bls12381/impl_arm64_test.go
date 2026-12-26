package bls12381

import (
	"testing"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/mul/shared/arm64/quorum_and_go_wallet_sdk_bls12381/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: mul},
}

// portOther measures the arm64 assembly of gnark-crypto.
func portOther(b *testing.B, x, y, z *fe) {
	golden.Ref(b, "asm:gnark", "chained", 48, func(N int) {
		for i := 0; i < N; i++ {
			upstream.Mul((*upstream.Element)(x), (*upstream.Element)(x), (*upstream.Element)(y))
		}
	})
	golden.Ref(b, "asm:gnark", "stream", 48, func(N int) {
		for i := 0; i < N; i++ {
			upstream.Mul((*upstream.Element)(z), (*upstream.Element)(x), (*upstream.Element)(y))
		}
	})
}
