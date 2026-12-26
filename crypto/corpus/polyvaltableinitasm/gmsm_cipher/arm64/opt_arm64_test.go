package cipher

import (
	"testing"

	"plan9asm/crypto/internal/check"
	upstream "plan9asm/crypto/corpus/polyvaltableinitasm/gmsm_cipher/arm64/upstream"
)

type optFn = func(h *[16]byte, table *polyvalAsmTable)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialPolyvalTableInitAsm)},
	{Name: "opt", Need: "pmull sha3", Fn: polyvalTableInitAsm},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		for k := 0; k < 300; k++ {
			h := check.New[[16]byte](k)
			check.Fill(rng, h[:])
			switch k % 6 { // the bits that decide the conversion and the doubling
			case 0:
				h[0] |= 1
				h[15] |= 0x80
			case 1:
				*h = [16]byte{}
			case 2:
				for i := range h {
					h[i] = 0xff
				}
			}
			tbl := check.New[polyvalAsmTable](k + 1)
			check.Fill(rng, tbl[:])
			c := rec.Case(im.Name, "init", h)
			im.Fn(h, tbl)
			c.Out(tbl)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	h := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	var tbl polyvalAsmTable
	check.Bench(b, impls, "init", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&h, &tbl)
		}
	})
}
