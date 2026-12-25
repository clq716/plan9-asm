package elliptic

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256SelectBase/linux_ehoney/upstream"
)

type optFn = func(point, table []uint64, idx int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256SelectBase)},
	{Name: "opt", Fn: p256SelectBase, Need: "sha3"},
}

const entries, words = 32, 8

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		indexes := append(check.Lens(entries+4), 31, 32, 33, 48, 64, 128, 240, 255, 256, 257, 272, 1<<16+1, 1<<32, 1<<32+1, 1<<63-1, -1, -15, -16, -255, -256, -1<<63, -1<<63+1)
		for place := range 6 { // before and after an inaccessible page, then the four alignments modulo 32
			for _, idx := range indexes {
				table, res := check.Place[uint64](place, entries*words), check.Place[uint64](idx, words)
				if place >= 2 {
					table = check.Off[uint64](8*(place-2), entries*words)
				}
				check.Fill(rng, table)
				if idx%5 == 4 { // the result may be an entry of the table
					res = table[place*words:][:words]
				}
				want := make([]uint64, words)
				if 0 < idx && idx <= entries {
					copy(want, table[(idx-1)*words:])
				}
				group := fmt.Sprint("place", place, "/idx", idx)
				c := rec.Case(im.Name, group, table, idx)
				im.Fn(res, table, idx)
				if d := check.Diff(res, want); d != "" {
					t.Fatalf("%s %s: %s", im.Name, group, d)
				}
				c.Out(table, res)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, off := range []int{0, 16} { // the table is always aligned to 32 bytes
		table, res := check.Off[uint64](off, entries*words), check.Off[uint64](0, words)
		check.Bench(b, impls, fmt.Sprint("table=", off, "mod32"), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(res, table, i%entries+1)
			}
		})
	}
}
