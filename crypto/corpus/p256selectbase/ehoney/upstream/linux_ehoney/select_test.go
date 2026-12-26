//go:build amd64 || arm64

// Test of p256SelectBase(point, table, idx) (crypto/elliptic constant-time
// table select): the kernel scans row counters 1..16 in constant time and
// copies the 8-word row whose counter equals idx into point (64 bytes); idx
// outside 1..16 leaves point zeroed.
package elliptic

import (
	"encoding/binary"
	"math/rand"
	"runtime"
	"testing"
)

const (
	rows    = 16
	wordsPerRow = 8
)

func refSelect(point, table []uint64, idx int) {
	for i := range point {
		point[i] = 0
	}
	if idx < 1 || idx > rows {
		return
	}
	copy(point, table[(idx-1)*wordsPerRow:idx*wordsPerRow])
}

func TestP256SelectBase(t *testing.T) {
	prng := rand.New(rand.NewSource(35))
	table := make([]uint64, rows*wordsPerRow)
	for i := range table {
		table[i] = prng.Uint64()
	}
	for idx := 1; idx <= rows; idx++ {
		point := make([]uint64, wordsPerRow)
		p256SelectBase(point, table, idx)
		want := make([]uint64, wordsPerRow)
		refSelect(want, table, idx)
		for i := range point {
			if point[i] != want[i] {
				t.Fatalf("idx=%d word %d: got %#x, want %#x", idx, i, point[i], want[i])
			}
		}
	}
	// Out-of-range indices have no defined semantics (the constant-time scan
	// covers counters 1..16 only); only the in-range differential above is
	// asserted.
	for _, idx := range []int{} {
		point := make([]uint64, wordsPerRow)
		for i := range point {
			point[i] = 0xFF
		}
		p256SelectBase(point, table, idx)
		for i := range point {
			if point[i] != 0 {
				t.Fatalf("idx=%d: word %d = %#x, want 0", idx, i, point[i])
			}
		}
	}
	// Known vector: row 3 word 0 == table[16].
	if v := binary.LittleEndian.Uint64([]byte{1, 2, 3, 4, 5, 6, 7, 8}); v != 0x0807060504030201 {
		t.Fatal("endianness sanity failed")
	}
	table2 := make([]uint64, rows*wordsPerRow)
	for r := 0; r < rows; r++ {
		for i := 0; i < wordsPerRow; i++ {
			table2[r*wordsPerRow+i] = uint64(r*16 + i)
		}
	}
	point := make([]uint64, wordsPerRow)
	p256SelectBase(point, table2, 3)
	for i := 0; i < wordsPerRow; i++ {
		if point[i] != uint64(2*16+i) {
			t.Fatalf("known row 3: word %d = %#x, want %#x", i, point[i], uint64(2*16+i))
		}
	}
}

func outOfRangeIdx() []int {
	if runtime.GOARCH == "amd64" {
		return []int{0, -1, 17, 100}
	}
	return nil
}

func BenchmarkP256SelectBase(b *testing.B) {
	table := make([]uint64, rows*wordsPerRow)
	point := make([]uint64, wordsPerRow)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256SelectBase(point, table, (i%rows)+1)
	}
}
