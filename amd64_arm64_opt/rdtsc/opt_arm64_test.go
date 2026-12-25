package rdtsc

import (
	"testing"
	"time"

	"plan9asm/amd64_arm64_opt/internal/check"
	"plan9asm/amd64_arm64_opt/rdtsc/upstream"
)

type optFn = func() uint64

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: upstream.OfficialRdtsc},
	{Name: "opt", Need: "ecv", Fn: rdtsc},
}

var sink uint64

// TestOpt reads the counter before and after a chain of divisions with each version and
// compares with the official one: the read must not be done before the chain is finished.
func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		c := rec.Case(im.Name, "all")
		official := impls[0].Fn
		z, d := uint64(1)<<60, uint64(3)
		bad := [3]int{}
		for i := range 3000 {
			a := official()
			for range i % 60 {
				z = z/d | 1<<60
			}
			b := im.Fn()
			sink += z
			e := official()
			if b < a || b > e {
				bad[0]++
			}
			if n := uint64(i % 60); (b-a+1)*29 < n*6*8/10 { // at least 6 cycles per division, 29 cycles per tick
				bad[1]++
			}
		}
		t0, a := time.Now(), im.Fn()
		for time.Since(t0) < 2*time.Millisecond {
		}
		b, ns := im.Fn(), float64(time.Since(t0))
		if r := float64(b-a) * 10 / ns; r < 0.98 || r > 1.02 { // 100 MHz
			bad[2]++
		}
		if bad != [3]int{} {
			t.Errorf("%s: %d reads out of order, %d too early, %d wrong rate", im.Name, bad[0], bad[1], bad[2])
		}
		c.Out(bad[:])
	})
}

func BenchmarkOpt(b *testing.B) {
	check.Bench(b, impls, "one", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			sink += fn()
		}
	})
}
