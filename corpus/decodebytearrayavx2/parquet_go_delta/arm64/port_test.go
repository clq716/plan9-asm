//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte, prefix, suffix []int32) int

// refDecode is the scalar definition.
func refDecode(dst, src []byte, prefix, suffix []int32) int {
	var last []byte
	i := 0
	for k := range suffix {
		start := i
		i += copy(dst[i:], last[:prefix[k]])
		i += copy(dst[i:], src[:suffix[k]])
		src = src[suffix[k]:]
		last = dst[start:i]
	}
	return i
}

// portLengths fills valid prefix and suffix lengths and returns the number of
// source and destination bytes.
func portLengths(rng *rand.Rand, prefix, suffix []int32, maxPrefix, maxSuffix int32) (ns, nd int) {
	last := int32(0)
	for k := range suffix {
		prefix[k] = rng.Int32N(min(last, maxPrefix) + 1)
		if rng.IntN(4) == 0 {
			prefix[k] = min(last, maxPrefix)
		}
		suffix[k] = rng.Int32N(maxSuffix + 1)
		last = prefix[k] + suffix[k]
		ns += int(suffix[k])
		nd += int(last)
	}
	return ns, nd
}

// portSlack is what the original reads and writes beyond the last value.
const portSlack = 32

func portSpace(n int) int {
	if runtime.GOARCH == "amd64" {
		return n + portSlack
	}
	return n
}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, prefix, suffix []int32, ns, nd int) {
			t.Helper()
			src := golden.Place[byte](k, ns)
			golden.Fill(rng, src)
			want := make([]byte, nd)
			refDecode(want, src, prefix, suffix)
			// Only the original gets the padding it needs behind dst.
			dst := golden.Place[byte](k/2, portSpace(nd))
			c := rec.Case(im.Name, group, src, prefix, suffix)
			got := im.Fn(dst, src, prefix, suffix)
			if got != nd {
				t.Fatalf("%s %s k=%d: returned %d, want %d", im.Name, group, k, got, nd)
			}
			if d := golden.Diff(dst[:nd], want); d != "" {
				t.Fatalf("%s %s k=%d: %s\nprefix %v\nsuffix %v", im.Name, group, k, d, prefix, suffix)
			}
			c.Out(dst[:nd], got)
		}
		for n := 0; n < 24; n++ {
			for k, limit := range [][2]int32{{8, 8}, {16, 24}, {40, 40}, {100, 20}, {20, 100}, {300, 90}, {32, 32}, {64, 1}, {400, 300}} {
				prefix, suffix := golden.Buf[int32](n), golden.Buf[int32](n)
				ns, nd := portLengths(rng, prefix, suffix, limit[0], limit[1])
				run(fmt.Sprint("n", n), k+n, prefix, suffix, ns, nd)
			}
		}
		for k, limit := range [][2]int32{{100, 20}, {150, 90}} {
			const n = 300 // more entries than the longest prefix has bytes
			prefix, suffix := golden.Buf[int32](n), golden.Buf[int32](n)
			ns, nd := portLengths(rng, prefix, suffix, limit[0], limit[1])
			run(fmt.Sprint("n", n), k, prefix, suffix, ns, nd)
		}
		// Every pair of prefix and suffix length around the vector sizes, after
		// a value that is exactly as long as the prefix or longer.
		for p := int32(0); p <= 100; p += 1 + p/34*3 {
			for s := int32(0); s <= 100; s += 1 + s/34*3 {
				prefix, suffix := golden.Buf[int32](3), golden.Buf[int32](3)
				prefix[0], prefix[1], prefix[2] = 0, p, p+s
				suffix[0], suffix[1], suffix[2] = p+(p+s)%2, s, (p^s)&1
				run(fmt.Sprint("prefix ", p/8), int(p+s), prefix, suffix, int(suffix[0]+suffix[1]+suffix[2]), int(suffix[0]+p+s+prefix[2]+suffix[2]))
			}
		}
	})
}

var sink int

func BenchmarkPort(b *testing.B) {
	for _, limit := range [][2]int32{{8, 8}, {16, 16}, {40, 40}, {20, 100}, {1000, 1000}} {
		const n = 256
		rng := golden.NewRand(1)
		prefix, suffix := make([]int32, n), make([]int32, n)
		ns, nd := portLengths(rng, prefix, suffix, limit[0], limit[1])
		src, dst := make([]byte, ns+64), make([]byte, nd+64)
		label := fmt.Sprintf("n=256/prefix<=%d,suffix<=%d", limit[0], limit[1])
		golden.Bench(b, impls, label, nd, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				sink += fn(dst, src, prefix, suffix)
			}
		})
		golden.Ref(b, "go", label, nd, func(N int) {
			for i := 0; i < N; i++ {
				sink += refDecode(dst, src, prefix, suffix)
			}
		})
	}
}
