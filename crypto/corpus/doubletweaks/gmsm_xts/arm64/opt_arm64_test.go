package xts

import (
	"encoding/binary"
	"fmt"
	"testing"

	upstream "plan9asm/crypto/corpus/doubletweaks/gmsm_xts/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(tweak *[blockSize]byte, tweaks []byte, isGB bool)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDoubleTweaks)},
	{Name: "opt", Fn: doubleTweaks},
}

func refMul2(t *[16]byte, gb bool) {
	if !gb {
		lo, hi := binary.LittleEndian.Uint64(t[:]), binary.LittleEndian.Uint64(t[8:])
		c := hi >> 63
		hi, lo = hi<<1|lo>>63, lo<<1^0x87*c
		binary.LittleEndian.PutUint64(t[:], lo)
		binary.LittleEndian.PutUint64(t[8:], hi)
		return
	}
	a, b := binary.BigEndian.Uint64(t[:]), binary.BigEndian.Uint64(t[8:])
	c := b & 1
	a, b = a>>1^0xE1<<56*c, b>>1|a<<63
	binary.BigEndian.PutUint64(t[:], a)
	binary.BigEndian.PutUint64(t[8:], b)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		k := 0
		// the official code needs at least one block (len < 16 runs past the buffer)
		for _, n := range check.Lens(300, 511, 512, 1024, 1040)[16:] {
			for _, gb := range []bool{false, true} {
				k++
				x := check.New[[blockSize]byte](k)
				check.Fill(rng, x[:])
				out := check.Place[byte](k, n)
				check.Fill(rng, out)
				want, wantX := append([]byte(nil), out...), *x
				for i := 0; i+16 <= n; i += 16 {
					copy(want[i:], wantX[:])
					refMul2(&wantX, gb)
				}
				c := rec.Case(im.Name, fmt.Sprint("gb", gb, "b", min(n/16, 9)), x, out, gb)
				im.Fn(x, out, gb)
				if d := check.Diff(out, want); d != "" || *x != wantX {
					t.Fatalf("%s n=%d gb=%v: tweaks %s, tweak %x want %x", im.Name, n, gb, d, *x, wantX)
				}
				c.Out(x, out)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, c := range []struct {
		n  int
		gb bool
	}{{128, false}, {128, true}, {1024, false}} {
		x := [blockSize]byte{1, 2, 3, 4}
		out := make([]byte, c.n)
		check.Bench(b, impls, fmt.Sprint("n=", c.n, "-gb=", c.gb), c.n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&x, out, c.gb)
			}
		})
	}
}
