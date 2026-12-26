//go:build amd64 || arm64

// Differential test of crc32Int64BatchHash (matrixorigin hashtable) against
// hash/crc32 Castagnoli: for each input word w the kernel copies w and then
// overwrites the low 32 bits with CRC32Q(w) computed from the all-ones
// initial state, i.e. ^crc32.Update(0, Castagnoli, 8 little-endian bytes).
package hashtable

import (
	"encoding/binary"
	"hash/crc32"
	"math/bits"
	"math/rand"
	"testing"
	"unsafe"
)

var castTable = crc32.MakeTable(crc32.Castagnoli)

func refCrc32Int64(w uint64) uint64 {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], w)
	crc := crc32.Update(0, castTable, b[:])
	return (w & 0xFFFFFFFF00000000) | uint64(^crc)
}

func TestCrc32Int64BatchHash(t *testing.T) {
	prng := rand.New(rand.NewSource(34))
	for _, n := range []int{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 64, 100} {
		alloc := n
		if alloc == 0 {
			alloc = 1 // keep &words[0] valid; kernel ignores it for n=0
		}
		words := make([]uint64, alloc)
		hashes := make([]uint64, alloc+8)
		for i := range words {
			words[i] = prng.Uint64()
		}
		crc32Int64BatchHash(unsafe.Pointer(&words[0]), &hashes[0], n)
		for i := 0; i < n; i++ {
		w := words[i]
			want := refCrc32Int64(w)
			if hashes[i] != want {
				t.Fatalf("n=%d i=%d: got %#x, want %#x", n, i, hashes[i], want)
			}
		}
		// Words beyond the written CRC stay as copied originals (padded copy
		// region only for the batch loop, so check only the first n).
		_ = bits.OnesCount64(hashes[0])
	}
}

// TestCrc32Int64BatchHashKnownVector checks a fixed word.
func TestCrc32Int64BatchHashKnownVector(t *testing.T) {
	w := uint64(0x0123456789abcdef)
	want := refCrc32Int64(w)
	var hashes [4]uint64
	crc32Int64BatchHash(unsafe.Pointer(&w), &hashes[0], 1)
	if hashes[0] != want {
		t.Fatalf("got %#x, want %#x", hashes[0], want)
	}
}

func BenchmarkCrc32Int64BatchHash(b *testing.B) {
	words := make([]uint64, 256)
	hashes := make([]uint64, 256)
	d := uintptr(unsafe.Pointer(&words[0]))
	h := uintptr(unsafe.Pointer(&hashes[0]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc32Int64BatchHash(unsafe.Pointer(d), (*uint64)(unsafe.Pointer(h)), 256)
	}
}
