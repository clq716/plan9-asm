package base58

import (
	"encoding/binary"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/encodeMatMul32/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(src *[32]byte, intermediate *[intermediateSz32]uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEncodeMatMul32)},
	{Name: "opt", Fn: encodeMatMul32},
}

func refEncode(src *[32]byte) (r [intermediateSz32]uint64) {
	for i := 0; i < binarySz32; i++ {
		b := uint64(binary.BigEndian.Uint32(src[4*i:]))
		for k := 0; k < intermediateSz32-1; k++ {
			r[k+1] += b * uint64(encTable32[i][k])
		}
	}
	return r
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 64; k++ {
			src := check.New[[32]byte](k)
			dst := check.New[[intermediateSz32]uint64](k + 1)
			check.Fill(rng, src[:])
			check.Fill(rng, dst[:]) // all of it is overwritten
			switch k {
			case 0:
				*src = [32]byte{}
			case 1:
				for i := range src {
					src[i] = 0xff
				}
			case 2, 3:
				*src = [32]byte{}
				src[31-k] = 1 // one bit in a single word
			}
			want := refEncode(src)
			c := rec.Case(im.Name, "src", src)
			im.Fn(src, dst)
			if *dst != want {
				t.Fatalf("%s k=%d: %x, want %x", im.Name, k, *dst, want)
			}
			c.Out(dst)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	var src [32]byte
	var dst [intermediateSz32]uint64
	check.Fill(check.NewRand(2), src[:])
	check.Bench(b, impls, "32 bytes", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&src, &dst)
		}
	})
	// chained: which key comes next depends on the last result
	keys := make([][32]byte, 8)
	for i := range keys {
		check.Fill(check.NewRand(uint64(i)), keys[i][:])
	}
	check.Bench(b, impls, "chained", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&keys[dst[8]&7], &dst)
		}
	})
}
