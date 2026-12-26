//go:build plan9_record

package deflate

import (
	"bytes"
	"testing"

	"plan9asm/internal/golden"
)

// Declared in the original's test files.

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type token uint32

type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2 bmi2", Fn: encodeTokensArchV3},
}

// TestPortDefect shows why groups that end in the byte of their middle are not
// recorded: the original damages the output of the group that follows.
func TestPortDefect(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		bad := 0
		for i := 0; i < 100; i++ {
			h := exactHist(rng, i, ^uint32(0))
			tokens := make([]token, 88)
			for j := range tokens {
				n := 9 // 36 bits for the first half of a group
				if j%8 >= 4 {
					n = 1 - j%4/3 // 3 bits for the second
				}
				if j >= 72 {
					n = 10
				}
				tokens[j] = exactToken(rng, h, n, false)
			}
			buf := &BitBuf{output: make([]byte, 1000), bits: 1, bitLen: i % 8}
			buf.bits &= 1<<buf.bitLen - 1
			n, bits, wrong := refEncode(h, tokens, buf)
			if got := im.Fn(h, tokens, buf); got != n {
				t.Fatalf("%s: %d tokens, want %d", im.Name, got, n)
			}
			if !bytes.Equal(buf.output[:buf.idx], bits.out[:buf.idx]) {
				bad++
				if !wrong {
					t.Fatalf("%s: wrong output that the reference does not predict", im.Name)
				}
			}
		}
		if bad == 0 {
			t.Fatalf("%s: the defect does not show", im.Name)
		}
		t.Logf("%d of 100 outputs are wrong", bad)
	})
}
