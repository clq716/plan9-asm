package chacha20

import (
	"testing"

	"plan9asm/crypto/corpus/blocksamd64sse2/chacha20_shared/arm64/psiphon_tunnel_core/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: blocksNEON},
}

// portOther benchmarks golang.org/x/crypto, which handles only groups of 256 bytes.
func portOther(b *testing.B, label string, p []byte) {
	if len(p)%256 == 0 {
		golden.Ref(b, "asm:xcrypto", label, len(p), func(N int) {
			for i := 0; i < N; i++ {
				upstream.XORKeyStream(p, p, new([8]uint32), new([3]uint32), new(uint32))
			}
		})
	}
}

// TestPortUnaligned uses a state that is only 4-byte aligned, which faults on amd64.
func TestPortUnaligned(t *testing.T) {
	rng := golden.NewRand(3)
	for n := 0; n < 20; n++ {
		s := golden.Off[uint32](4*(n%4), 16)
		in, out, want := make([]byte, 64*n+1), make([]byte, 64*n+1), make([]byte, 64*n+1)
		golden.Fill(rng, s)
		golden.Fill(rng, in[:64*n])
		wantState := [16]uint32(s)
		refBlocks(&wantState, in[:64*n], want)
		blocksNEON(&s[0], &in[0], &out[0], uint(n))
		if string(out) != string(want) || [16]uint32(s) != wantState {
			t.Fatalf("%d blocks with an unaligned state are wrong", n)
		}
	}
}
