package subtle

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/xorBytes/linux_tango_and_psiphon_tunnel_core/upstream"
)

type optFn = func(dst, a, b *byte, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialXorBytes)},
	{Name: "opt", Need: "sve", Fn: xorBytes},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(330, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 8; k++ {
				var a, b, dst []byte
				if k < 4 {
					a, b, dst = check.Place[byte](k, n+1), check.Place[byte](k/2, n+1), check.Place[byte](k+1, n+1)
					a, b, dst = a[k&1^1:][:n], b[k/2&1^1:][:n], dst[k&1:][:n]
				} else {
					a, b, dst = check.Off[byte](rng.IntN(64), n), check.Off[byte](rng.IntN(64), n), check.Off[byte](rng.IntN(64), n)
				}
				check.Fill(rng, a)
				check.Fill(rng, b)
				want := make([]byte, n)
				for i := range want {
					want[i] = a[i] ^ b[i]
				}
				// the operands may be the destination
				switch rng.IntN(4) {
				case 0:
					dst = a
				case 1:
					dst = b
				}
				p := func(s []byte) *byte {
					if n == 0 {
						return nil
					}
					return &s[0]
				}
				r := rec.Case(im.Name, fmt.Sprint("n", n/8*8), a, b)
				im.Fn(p(dst), p(a), p(b), n)
				if d := check.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d: %s", im.Name, n, d)
				}
				r.Out(dst, a, b)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, dst, x, y []byte) {
		n := len(dst)
		check.Bench(b, impls, label, n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], &x[0], &y[0], n)
			}
		})
	}
	for _, n := range []int{8, 16, 31, 64, 200, 512, 1024, 4096, 65536} {
		run(fmt.Sprint("n=", n), check.Off[byte](0, n), check.Off[byte](0, n), check.Off[byte](0, n))
	}
	for _, n := range []int{16, 200, 4096} {
		x := check.Off[byte](0, n)
		run(fmt.Sprint("in place/n=", n), x, x, check.Off[byte](0, n))
	}
	for _, n := range []int{64, 200, 4096} {
		run(fmt.Sprint("unaligned/n=", n), check.Off[byte](1, n), check.Off[byte](10, n), check.Off[byte](23, n))
	}
	run("unaligned a/n=4096", check.Off[byte](0, 4096), check.Off[byte](5, 4096), check.Off[byte](0, 4096))
	run("aligned to 16/n=4096", check.Off[byte](16, 4096), check.Off[byte](32, 4096), check.Off[byte](48, 4096))
	for _, m := range []int{16, 64, 256} {
		rng := check.NewRand(3)
		lens := make([]int, 16384)
		for i := range lens {
			lens[i] = 1 + rng.IntN(m)
		}
		dst, x, y := check.Off[byte](0, m), check.Off[byte](0, m), check.Off[byte](0, m)
		check.Bench(b, impls, fmt.Sprint("n=1..", m), m/2, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], &x[0], &y[0], lens[i%16384])
			}
		})
	}
}
