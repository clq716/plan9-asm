//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(prefix, suffix []int32, maxLength int) (totalPrefixLength, totalSuffixLength int, ok bool)

// refValidate is the scalar check. An invalid length among the first len&^7
// values clears the totals, as in the original assembly.
func refValidate(prefix, suffix []int32, maxLength int) (totalPrefix, totalSuffix int, ok bool) {
	last := 0
	prefix = prefix[:len(suffix)]
	for i := range suffix {
		p, n := int(prefix[i]), int(suffix[i])
		if p < 0 || n < 0 || p > last {
			if i < len(suffix)&^7 {
				return 0, 0, false
			}
			return totalPrefix, totalSuffix, false
		}
		totalPrefix += p
		totalSuffix += n
		last = p + n
	}
	return totalPrefix, totalSuffix, totalSuffix <= maxLength
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k, n, limit int, change func(prefix, suffix []int32)) {
			t.Helper()
			prefix, suffix := golden.Place[int32](k, n), golden.Place[int32](k+1, n)
			last := int32(0)
			for i := range suffix {
				prefix[i] = rng.Int32N(last + 1)
				if rng.IntN(3) == 0 {
					prefix[i] = last // the largest valid value
				}
				suffix[i] = rng.Int32N(int32(limit))
				last = prefix[i] + suffix[i]
			}
			change(prefix, suffix)
			_, total, _ := refValidate(prefix, suffix, 0)
			for _, maxLength := range []int{1 << 40, total, total - 1, -1} {
				wantP, wantS, wantOK := refValidate(prefix, suffix, maxLength)
				c := rec.Case(im.Name, group, prefix, suffix, maxLength)
				p, s, ok := im.Fn(prefix, suffix, maxLength)
				if p != wantP || s != wantS || ok != wantOK {
					t.Fatalf("%s %s k=%d max=%d: got %d %d %v, want %d %d %v", im.Name, group, k, maxLength, p, s, ok, wantP, wantS, wantOK)
				}
				c.Out(p, s, ok)
			}
		}
		none := func(prefix, suffix []int32) {}
		for _, n := range golden.Lens(66, 127, 128, 129, 1000) {
			run(fmt.Sprint("n", n), n, n, 16, none)
			run(fmt.Sprint("n", n), n+1, n, 1<<15, none)
		}
		// One invalid value at every position.
		for _, n := range []int{5, 8, 21, 47} {
			for at := 0; at < n; at++ {
				group := fmt.Sprint("n", n, " invalid")
				run(group, at, n, 100, func(p, s []int32) { p[at] = -1 << 31 })
				run(group, at, n, 100, func(p, s []int32) { p[at] = -1 })
				// The sum with the prefix stays positive and the next prefix valid.
				run(group, at, n, 100, func(p, s []int32) {
					p[at], s[at] = 0, -1<<31
					if at+1 < n {
						p[at+1] = 0
					}
				})
				run(group, at, n, 100, func(p, s []int32) {
					if at > 0 {
						p[at] = p[at-1] + s[at-1] + 1
					} else {
						p[at] = 1
					}
				})
			}
		}
	})
}

var sink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 64, 256, 4096} {
		prefix, suffix := make([]int32, n), make([]int32, n)
		for i := range prefix {
			if i > 0 {
				prefix[i] = 3
			}
			suffix[i] = int32(3 + i%13)
		}
		label, bytes := fmt.Sprint("n=", n), 8*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				p, s, _ := fn(prefix, suffix, 1<<30)
				sink += p + s
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				p, s, _ := refValidate(prefix, suffix, 1<<30)
				sink += p + s
			}
		})
	}
}
