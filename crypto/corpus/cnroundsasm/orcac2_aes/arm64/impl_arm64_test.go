package aes

import (
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "aes", Fn: CnRoundsAsm},
}

// TestPortUnaligned uses addresses that are not a multiple of 16, which fault on
// amd64.
func TestPortUnaligned(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for k := 0; k < 8; k++ {
		dst, src := golden.Off[uint64](8*(k&1), 2), golden.Off[uint64](8*(k>>1&1), 2)
		keys := golden.Off[uint64](8*(k>>2), 2*portRounds)
		golden.Fill(rng, src)
		golden.Fill(rng, keys)
		want := refBytes(src)
		for r := 0; r < portRounds; r++ {
			want = refRound(want, refBytes(keys[2*r:]))
		}
		CnRoundsAsm(&dst[0], &src[0], (*uint32)(unsafe.Pointer(&keys[0])))
		if got := refBytes(dst); got != want {
			t.Fatalf("k=%d: got %x want %x", k, got, want)
		}
	}
}
