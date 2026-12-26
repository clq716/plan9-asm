package xts

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/check"
	upstream "plan9asm/crypto/corpus/mul2/gmsm_xts/arm64/upstream"
)

type optFn = func(tweak *[blockSize]byte, isGB bool)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMul2)},
	{Name: "opt", Fn: mul2},
}

// refMul2: x*2 in GF(2^128), XTS (little-endian, 0x87) or GB/T 17964 (big-endian, reflected).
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
		for k := 0; k < 400; k++ {
			x := check.New[[blockSize]byte](k)
			check.Fill(rng, x[:])
			switch k % 8 { // the bits that decide the reduction
			case 0:
				x[15] |= 0x80
				x[7] |= 0x80
			case 1:
				x[15] &^= 0x80
				x[15] |= 1
			case 2:
				*x = [16]byte{}
			case 3:
				*x = [16]byte{0: 0xff, 1: 0xff, 2: 0xff, 3: 0xff, 4: 0xff, 5: 0xff, 6: 0xff, 7: 0xff, 8: 0xff, 9: 0xff, 10: 0xff, 11: 0xff, 12: 0xff, 13: 0xff, 14: 0xff, 15: 0xff}
			}
			gb := k%2 == 1
			want := *x
			refMul2(&want, gb)
			c := rec.Case(im.Name, fmt.Sprint("gb", gb), x, gb)
			im.Fn(x, gb)
			if *x != want {
				t.Fatalf("%s k=%d gb=%v: %x want %x", im.Name, k, gb, *x, want)
			}
			c.Out(x)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, gb := range []bool{false, true} {
		x := [blockSize]byte{1, 2, 3, 4}
		check.Bench(b, impls, fmt.Sprint("gb=", gb), 16, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&x, gb)
			}
		})
	}
}
