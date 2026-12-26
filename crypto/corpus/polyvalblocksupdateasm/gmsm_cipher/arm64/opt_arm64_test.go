package cipher

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/check"
	upstream "plan9asm/crypto/corpus/polyvalblocksupdateasm/gmsm_cipher/arm64/upstream"
)

type optFn = func(table *polyvalAsmTable, y *[16]byte, blocks []byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialPolyvalBlocksUpdateAsm)},
	{Name: "opt", Need: "pmull sha3", Fn: polyvalBlocksUpdateAsm},
}

func newRand(seed uint64) *rand.Rand { return check.NewRand(seed) }
func fill8(r *rand.Rand, b []byte)   { check.Fill(r, b) }

// polyTable is what polyvalTableInitAsm stores for the converted key b0: b0 and its
// powers built with the same multiplication as the GCM table.
func polyTable(b0 lanes) (t polyvalAsmTable) {
	k := lanes{b0[0] ^ b0[1], b0[0] ^ b0[1]}
	st(t[224:], b0)
	st(t[240:], k)
	p := b0
	for off := 192; off >= 0; off -= 32 {
		p = mulH(p, b0, k)
		st(t[off:], p)
		st(t[off+16:], lanes{p[0] ^ p[1], p[0] ^ p[1]})
	}
	return
}

// refUpdate: one multiplication per block, blocks in the internal form (halves swapped).
func refUpdate(t *polyvalAsmTable, y *[16]byte, blocks []byte) {
	x := swap(ld(y[:]))
	h, k := ld(t[224:]), ld(t[240:])
	for ; len(blocks) >= 16; blocks = blocks[16:] {
		x = mulH(xor(x, swap(ld(blocks))), h, k)
	}
	st(y[:], swap(x))
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		k := 0
		for _, n := range check.Lens(272, 383, 384, 385, 511, 1040, 2047) {
			k++
			tbl := check.New[polyvalAsmTable](k)
			*tbl = polyTable(lanes{rng.Uint64(), rng.Uint64()})
			blocks := check.Place[byte](k, n)
			fill8(rng, blocks)
			y := check.New[[16]byte](k + 1)
			fill8(rng, y[:])
			want := *y
			refUpdate(tbl, &want, blocks)
			c := rec.Case(im.Name, fmt.Sprint("b", min(n/16, 20)), tbl, y, blocks)
			im.Fn(tbl, y, blocks)
			if *y != want {
				t.Fatalf("%s n=%d: %x want %x", im.Name, n, *y, want)
			}
			c.Out(y)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	tbl := polyTable(lanes{0x0123456789abcdef, 0xfedcba9876543210})
	for _, n := range []int{16, 64, 128, 1024} {
		blocks := make([]byte, n)
		check.Fill(check.NewRand(5), blocks)
		var y [16]byte
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&tbl, &y, blocks)
			}
		})
	}
}
