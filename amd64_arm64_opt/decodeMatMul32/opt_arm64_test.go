package base58

import (
	"testing"

	upstream "plan9asm/amd64_arm64_opt/decodeMatMul32/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(intermediate *[intermediateSz32]uint64, bin *[binarySz32]uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDecodeMatMul32)},
	{Name: "opt", Fn: decodeMatMul32},
}

// refDecode is the sum over the whole table, whose skipped entries are zero
// and whose row 8 is {0, ..., 0, 1}.
func refDecode(in *[intermediateSz32]uint64) (r [binarySz32]uint64) {
	for i := 0; i < intermediateSz32; i++ {
		for k := 0; k < binarySz32; k++ {
			r[k] += in[i] * uint64(decTable32[i][k])
		}
	}
	return r
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 96; k++ {
			in := check.New[[intermediateSz32]uint64](k)
			out := check.New[[binarySz32]uint64](k + 1)
			check.Fill(rng, out[:]) // all of it is overwritten
			for i := range in {
				switch {
				case k < 32: // base-58^5 limbs, as the callers pass
					in[i] = rng.Uint64() % 656356768
				case k < 48: // below 2^32
					in[i] = uint64(rng.Uint32())
				case k < 56:
					in[i] = 1<<32 - 1
				default: // full 64-bit values in some positions
					in[i] = uint64(rng.Uint32())
					if rng.IntN(4) == 0 {
						in[i] = rng.Uint64()
					}
				}
			}
			if k == 60 {
				in[8] = ^uint64(0) // row 8 is only added: the fast path must allow it
			}
			if k >= 61 && k < 70 {
				*in = [intermediateSz32]uint64{}
				in[k-61] = 1 << 32 // one value just past the fast path
			}
			want := refDecode(in)
			c := rec.Case(im.Name, "in", in)
			im.Fn(in, out)
			if *out != want {
				t.Fatalf("%s k=%d: %x, want %x", im.Name, k, *out, want)
			}
			c.Out(out)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	var in [intermediateSz32]uint64
	var out [binarySz32]uint64
	rng := check.NewRand(2)
	for i := range in {
		in[i] = rng.Uint64() % 656356768
	}
	check.Bench(b, impls, "limbs", 72, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&in, &out)
		}
	})
	// chained: which input comes next depends on the last result
	ins := make([][intermediateSz32]uint64, 8)
	for j := range ins {
		for i := range ins[j] {
			ins[j][i] = rng.Uint64() % 656356768
		}
	}
	check.Bench(b, impls, "chained", 72, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&ins[out[7]&7], &out)
		}
	})
}
