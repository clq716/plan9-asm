package nistec

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256Select/linux_cloudflare_go_nistec/upstream"
)

type optFn = func(res *P256Point, table *p256Table, idx int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256Select)},
	{Name: "opt", Fn: p256Select, Need: "sha3"},
}

func words(p []P256Point) []uint64 {
	var w []uint64
	for _, x := range p {
		w = append(append(append(w, x.x[:]...), x.y[:]...), x.z[:]...)
	}
	return w
}

func fill(rng interface{ Uint64() uint64 }, p []P256Point) {
	for i := range p {
		for j := range 4 {
			p[i].x[j], p[i].y[j], p[i].z[j] = rng.Uint64(), rng.Uint64(), rng.Uint64()
		}
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		indexes := append(check.Lens(20), 31, 32, 33, 48, 64, 128, 240, 255, 256, 257, 272, 1<<16+1, 1<<32, 1<<32+1, 1<<63-1, -1, -15, -16, -255, -256, -1<<63, -1<<63+1)
		for place := range 6 { // before and after an inaccessible page, then the four alignments modulo 32
			for _, idx := range indexes {
				table, res := check.Place[P256Point](place, 16), check.Place[P256Point](idx, 1)
				if place >= 2 {
					table = check.Off[P256Point](8*(place-2), 16)
				}
				fill(rng, table)
				if idx%5 == 4 { // the result may be an entry of the table
					res = table[place : place+1]
				}
				var want P256Point
				if 0 < idx && idx <= 16 {
					want = table[idx-1]
				}
				group := fmt.Sprint("place", place, "/idx", idx)
				c := rec.Case(im.Name, group, table, idx)
				im.Fn(&res[0], (*p256Table)(table), idx)
				if d := check.Diff(words(res), words([]P256Point{want})); d != "" {
					t.Fatalf("%s %s: %s", im.Name, group, d)
				}
				c.Out(table, res)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for off := 0; off < 32; off += 8 {
		table, res := (*p256Table)(check.Off[P256Point](off, 16)), &check.Off[P256Point](0, 1)[0]
		check.Bench(b, impls, fmt.Sprint("table=", off, "mod32"), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(res, table, i&15+1)
			}
		})
	}
}
