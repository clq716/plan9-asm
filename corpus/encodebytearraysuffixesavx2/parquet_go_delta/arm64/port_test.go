//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"runtime"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte, prefix, suffix []int32) (i, j, k int)

// refSuffixes is the scalar definition for slices that do not overlap.
func refSuffixes(dst, src []byte, prefix, suffix []int32) (i, j, k int) {
	prefix = prefix[:len(suffix)]
	for k = 0; k < len(suffix) && len(dst)-j >= 32 && suffix[k] <= 128; k++ {
		i += int(prefix[k])
		n := copy(dst[j:], src[i:i+int(suffix[k])])
		i += n
		j += n
	}
	return i, j, k
}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// spare is the dst space beyond all the suffixes.
		run := func(group string, k int, prefix, suffix []int32, spare int) {
			t.Helper()
			ns, nd := 0, spare
			for i := range suffix {
				ns += int(prefix[i] + suffix[i])
				nd += int(suffix[i])
			}
			src := golden.Place[byte](k, ns)
			golden.Fill(rng, src)
			dst := golden.Place[byte](k/2, nd)
			want := append([]byte(nil), dst...)
			wantI, wantJ, wantK := refSuffixes(want, src, prefix, suffix)
			c := rec.Case(im.Name, group, src, prefix, suffix, nd)
			i, j, done := im.Fn(dst, src, prefix, suffix)
			if i != wantI || j != wantJ || done != wantK {
				t.Fatalf("%s %s k=%d: got %d %d %d, want %d %d %d", im.Name, group, k, i, j, done, wantI, wantJ, wantK)
			}
			if d := golden.Diff(dst[:j], want[:j]); d != "" {
				t.Fatalf("%s %s k=%d: %s\nprefix %v\nsuffix %v", im.Name, group, k, d, prefix, suffix)
			}
			c.Out(dst[:j], i, j, done)
			if runtime.GOARCH == "arm64" { // the original stores whole vectors
				if d := golden.Diff(dst[j:], want[j:]); d != "" {
					t.Fatalf("%s %s k=%d: beyond the output: %s", im.Name, group, k, d)
				}
			}
		}
		for n := 0; n < 24; n++ {
			for k, limit := range []int32{8, 16, 32, 33, 64, 128, 140} {
				prefix, suffix := golden.Buf[int32](n), golden.Buf[int32](n)
				for i := range suffix {
					prefix[i], suffix[i] = rng.Int32N(20), rng.Int32N(limit+1)
				}
				run(fmt.Sprint("n", n), k+n, prefix, suffix, []int{0, 32, 100}[n%3])
			}
		}
		for s := int32(0); s <= 130; s++ {
			for k := 0; k < 4; k++ {
				prefix, suffix := golden.Buf[int32](3), golden.Buf[int32](3)
				prefix[0], prefix[1], prefix[2] = int32(k), s%5, 1
				suffix[0], suffix[1], suffix[2] = 3, s, 5
				run(fmt.Sprint("suffix ", s/8), k, prefix, suffix, 32*(k%3)+k/2)
			}
		}
		// Less than 32 bytes of dst left at the start, exactly 32, and more.
		for spare := 0; spare < 70; spare++ {
			prefix, suffix := golden.Buf[int32](8), golden.Buf[int32](8)
			clear(prefix)
			clear(suffix)
			suffix[1], suffix[5] = 1, 2
			run("room", spare, prefix, suffix, spare)
		}
		run("no entries", 0, nil, nil, 64)
		run("no entries", 1, golden.Buf[int32](5), golden.Buf[int32](3)[:0], 77)
		// Overlapping slices are refused, adjacent ones are not.
		mem := golden.Buf[byte](400)
		golden.Fill(rng, mem)
		prefix, suffix := golden.Buf[int32](4), golden.Buf[int32](4)
		for i := range suffix {
			prefix[i], suffix[i] = 1, 9
		}
		for _, at := range [][4]int{{0, 100, 99, 200}, {99, 200, 0, 100}, {0, 100, 0, 100}, {50, 90, 0, 200}, {0, 200, 50, 140}, {0, 100, 100, 200}, {100, 200, 0, 100}} {
			dst, src := mem[at[0]:at[1]], mem[at[2]:at[3]]
			before := append([]byte(nil), src...)
			c := rec.Case(im.Name, "overlap", mem, prefix, suffix)
			i, j, k := im.Fn(dst, src, prefix, suffix)
			want := [3]int{}
			if at[0] >= at[3] || at[2] >= at[1] {
				want = [3]int{40, 36, 4}
			}
			if got := [3]int{i, j, k}; got != want {
				t.Fatalf("%s overlap %v: got %v, want %v", im.Name, at, got, want)
			}
			if d := golden.Diff(src, before); d != "" {
				t.Fatalf("%s overlap %v: src %s", im.Name, at, d)
			}
			for n := range 4 {
				if d := golden.Diff(dst[:j][min(j, 9*n):min(j, 9*n+9)], src[min(i, 10*n+1):min(i, 10*n+10)]); d != "" {
					t.Fatalf("%s overlap %v: %s", im.Name, at, d)
				}
			}
			c.Out(mem[:0], i, j, k, dst[:j])
			golden.Fill(rng, mem)
		}
	})
}

var sink int

func BenchmarkPort(b *testing.B) {
	for _, limit := range []int32{8, 16, 32, 64, 128} {
		const n = 256
		rng := golden.NewRand(1)
		prefix, suffix := make([]int32, n), make([]int32, n)
		ns, nd := 0, 0
		for i := range suffix {
			prefix[i], suffix[i] = rng.Int32N(16), rng.Int32N(limit+1)
			ns += int(prefix[i] + suffix[i])
			nd += int(suffix[i])
		}
		src, dst := make([]byte, ns+64), make([]byte, nd+64)
		label := fmt.Sprintf("n=256/suffix<=%d", limit)
		golden.Bench(b, impls, label, nd, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				_, j, _ := fn(dst, src, prefix, suffix)
				sink += j
			}
		})
		golden.Ref(b, "go", label, nd, func(N int) {
			for i := 0; i < N; i++ {
				_, j, _ := refSuffixes(dst, src, prefix, suffix)
				sink += j
			}
		})
	}
}
