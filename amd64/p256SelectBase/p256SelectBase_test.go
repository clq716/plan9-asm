package elliptic

import "testing"

// p256SelectBase scans a 64-entry precomputed table of 8-word points and
// copies entry idx (1-based) into point; idx outside 1..64 yields zero.
// Verified here against a synthetic table with known contents.
func TestP256SelectBase(t *testing.T) {
	const entries = 64
	const words = 8 // one point is 64 bytes (8 uint64)
	table := make([]uint64, entries*words)
	for e := 0; e < entries; e++ {
		for k := 0; k < words; k++ {
			table[e*words+k] = uint64(e+1)*0x100000000000000 + uint64(k)*0x0101010101010101 + 1
		}
	}
	for _, idx := range []int{1, 2, 17, 32, 63, 64} {
		point := make([]uint64, words)
		p256SelectBase(point, table, idx)
		for k := 0; k < words; k++ {
			want := table[(idx-1)*words+k]
			if point[k] != want {
				t.Fatalf("idx=%d word[%d] = %#x, want %#x", idx, k, point[k], want)
			}
		}
	}
	for _, idx := range []int{0, 65, -1} {
		point := make([]uint64, words)
		p256SelectBase(point, table, idx)
		for k := range point {
			if point[k] != 0 {
				t.Fatalf("idx=%d: non-zero word[%d] = %#x", idx, k, point[k])
			}
		}
	}
}

func BenchmarkP256SelectBase(b *testing.B) {
	table := make([]uint64, 64*8)
	point := make([]uint64, 8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256SelectBase(point, table, (i%64)+1)
	}
}
