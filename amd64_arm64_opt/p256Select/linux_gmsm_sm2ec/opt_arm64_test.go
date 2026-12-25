package sm2ec

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256Select/linux_gmsm_sm2ec/upstream"
)

type optFn = func(res *SM2P256Point, table *p256Table, idx, limit int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256Select)},
	{Name: "opt", Fn: p256Select, Need: "sha3"},
}

const words = 12

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for place := range 6 {  // before and after an inaccessible page, then the four alignments modulo 32
			for _, limit := range []int{32, 1, 2, 15, 16, 17, 31, 33, 48, 50} { // callers pass 32
				for _, idx := range append(check.Lens(limit+1), 64, 128, 255, 256, 257, 272, 1<<16+1, 1<<32, 1<<32+1, 1<<63-1, -1, -15, -16, -255, -256, -1<<63, -1<<63+1) {
					if limit != 32 && idx > 1 && idx < limit-1 && (idx+limit+place)%8 != 0 {
						continue
					}
					table, res := check.Place[uint64](place, limit*words), check.Place[uint64](idx, words)
					if place >= 2 {
						table = check.Off[uint64](8*(place-2), limit*words)
					}
					check.Fill(rng, table)
					if idx%5 == 4 { // the result may be an entry of the table
						res = table[place%limit*words:][:words]
					}
					want := make([]uint64, words)
					if i := int(uint32(idx)); 0 < i && i <= limit { // the official code compares 32 bits
						copy(want, table[(i-1)*words:])
					}
					group := fmt.Sprint("place", place, "/limit", limit)
					c := rec.Case(im.Name, group, table, idx, limit)
					im.Fn((*SM2P256Point)(unsafe.Pointer(&res[0])), (*p256Table)(unsafe.Pointer(&table[0])), idx, limit)
					if d := check.Diff(res, want); d != "" {
						t.Fatalf("%s %s idx %d: %s", im.Name, group, idx, d)
					}
					c.Out(table, res)
				}
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for off := 0; off < 32; off += 8 {
		table, res := (*p256Table)(check.Off[SM2P256Point](off, 32)), &check.Off[SM2P256Point](0, 1)[0]
		check.Bench(b, impls, fmt.Sprint("table=", off, "mod32"), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(res, table, i&31+1, 32)
			}
		})
	}
}
