//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"runtime"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte, prefix, suffix []int32) int

// refDecode is the scalar definition; the value before the first one is zero.
func refDecode(dst, src []byte, prefix, suffix []int32) int {
	var zero [16]byte
	last := zero[:]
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

func portSpace(n int) int {
	if runtime.GOARCH == "amd64" {
		return n + 32 // the original stores whole vectors
	}
	return n
}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, prefix, suffix []int32) {
			t.Helper()
			ns, nd := 0, 0
			for i := range suffix {
				ns += int(suffix[i])
				nd += int(prefix[i] + suffix[i])
			}
			src := golden.Place[byte](k, ns)
			golden.Fill(rng, src)
			want := make([]byte, nd)
			refDecode(want, src, prefix, suffix)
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
		// 16-byte values with random prefixes, also in the first value.
		for n := 0; n < 40; n++ {
			for k := 0; k < 8; k++ {
				prefix, suffix := golden.Buf[int32](n), golden.Buf[int32](n)
				for i := range suffix {
					prefix[i] = rng.Int32N(17)
					suffix[i] = 16 - prefix[i]
				}
				run(fmt.Sprint("n", n), k, prefix, suffix)
				// Mixed lengths, each part up to 16.
				last := int32(16)
				for i := range suffix {
					if rng.IntN(2) == 0 {
						prefix[i] = rng.Int32N(min(last, 16) + 1)
						suffix[i] = rng.Int32N(17)
					} else {
						prefix[i] = min(last, prefix[i])
						suffix[i] = 16 - prefix[i]
					}
					last = prefix[i] + suffix[i]
				}
				run(fmt.Sprint("n", n), k, prefix, suffix)
			}
		}
		// Every pair of lengths up to 16, not only those that add up to 16.
		for p := int32(0); p <= 16; p++ {
			for s := int32(0); s <= 16; s++ {
				prefix, suffix := golden.Buf[int32](3), golden.Buf[int32](3)
				prefix[0], prefix[1], prefix[2] = (p+s)%2, p, min(p+s, 16)
				suffix[0], suffix[1], suffix[2] = 16-(p+s)%2, s, s&3
				run(fmt.Sprint("prefix ", p), int(p+s), prefix, suffix)
			}
		}
		// Groups of eight values that have the same length other than 16.
		for length := int32(0); length <= 32; length++ {
			for k := 0; k < 4; k++ {
				prefix, suffix := golden.Buf[int32](18), golden.Buf[int32](18)
				prefix[0], suffix[0] = 0, 16
				for i := 1; i < len(suffix); i++ {
					low, high := max(length-16, 0), min(length, 16) // both parts are up to 16
					prefix[i] = []int32{low, high, low + rng.Int32N(high-low+1), low + rng.Int32N(high-low+1)}[k]
					prefix[i] = min(prefix[i], prefix[i-1]+suffix[i-1])
					suffix[i] = min(length-prefix[i], 16)
				}
				run(fmt.Sprint("length ", length), k, prefix, suffix)
			}
		}
		// All values have 16 bytes except some at every place of a group.
		for at := 1; at <= 16; at++ {
			for _, length := range []int32{0, 1, 15, 17, 31} {
				for k := 0; k < 4; k++ {
					prefix, suffix := golden.Buf[int32](18), golden.Buf[int32](18)
					prefix[0], suffix[0] = 0, 16
					for i := 1; i < len(suffix); i++ {
						size := int32(16)
						if i == at || k >= 2 && i > at && i < at+4 {
							size = length
						}
						prefix[i] = max(size-16, 0)
						if k&1 == 1 {
							prefix[i] = min(rng.Int32N(17), size)
						}
						prefix[i] = min(max(prefix[i], size-16), prefix[i-1]+suffix[i-1])
						suffix[i] = min(size-prefix[i], 16)
					}
					run(fmt.Sprint("odd at ", at), k, prefix, suffix)
				}
			}
		}
		// Each half of a group has one length, and prefixes are as long as possible.
		for k := 0; k < 64; k++ {
			prefix, suffix := golden.Buf[int32](26), golden.Buf[int32](26)
			prefix[0], suffix[0] = 0, 16
			length := int32(16)
			for i := 1; i < len(suffix); i++ {
				if i%4 == 1 {
					length = []int32{16, 17, 24, 32}[rng.IntN(4)]
				}
				prefix[i], suffix[i] = 16, length-16
			}
			run("halves", k, prefix, suffix)
		}
	})
}

var sink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 8, 64, 1024} {
		rng := golden.NewRand(1)
		prefix, suffix := make([]int32, n), make([]int32, n)
		for i := range suffix {
			prefix[i] = rng.Int32N(17)
			suffix[i] = 16 - prefix[i]
		}
		prefix[0], suffix[0] = 0, 16
		src, dst := make([]byte, 16*n+64), make([]byte, 16*n+64)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 16*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				sink += fn(dst, src, prefix, suffix)
			}
		})
		golden.Ref(b, "go", label, 16*n, func(N int) {
			for i := 0; i < N; i++ {
				sink += refDecode(dst, src, prefix, suffix)
			}
		})
	}
}
