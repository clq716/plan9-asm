package hashtable

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"testing"
	"unsafe"

	upstream "plan9asm/corpus/crc32int64batchhash/matrixone_hashtable/arm64/upstream"
	"plan9asm/internal/check"
)

type optFn = func(data unsafe.Pointer, hashes *uint64, length int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialCrc32Int64BatchHash)},
	{Name: "opt", Need: "crc32 pmull", Fn: crc32Int64BatchHash},
}

func ref(x uint64) uint64 {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], x)
	return x>>32<<32 | uint64(^crc32.Checksum(b[:], crc32.MakeTable(crc32.Castagnoli)))
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(50, 64, 255, 256) {
			for k := 0; k < 4; k++ {
				data := check.Place[uint64](k, n+1)[k&1 : n+k&1]
				check.Fill(rng, data)
				if k == 3 {
					check.FillEdge(rng, data)
				}
				hashes := check.Place[uint64](k/2, n)
				if k == 2 { // in place
					hashes = data
				}
				want := make([]uint64, n)
				for i, x := range data {
					want[i] = ref(x)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), data)
				im.Fn(unsafe.Pointer(unsafe.SliceData(data)), unsafe.SliceData(hashes), n)
				if d := check.Diff(hashes, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(hashes)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{8, 31, 64, 256, 1024} { // callers hash batches of up to 256 rows
		data, hashes := make([]uint64, n), make([]uint64, n)
		check.Fill(check.NewRand(2), data)
		check.Bench(b, impls, fmt.Sprint("rows=", n), 8*n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&data[0]), &hashes[0], n)
			}
		})
	}
}
