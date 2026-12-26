// Adapted from bytedance/tango/src/src/crypto/internal/fips140/nistec/p256_asm_test.go.
package nistec

import "testing"

type p256Element [4]uint64
type p256AffinePoint struct{ x, y p256Element }
type p256AffineTable [32]p256AffinePoint

func inputs() (table p256AffineTable) {
	for i := range table {
		n := uint64(i + 1)
		table[i] = p256AffinePoint{
			x: p256Element{n, n + 1, n + 2, n + 3},
			y: p256Element{n + 4, n + 5, n + 6, n + 7},
		}
	}
	return
}
func Check(t *testing.T) {
	t.Helper()
	table := inputs()
	original := table
	for idx := 0; idx <= len(table); idx++ {
		var want p256AffinePoint
		if idx != 0 {
			want = original[idx-1]
		}
		got := original[len(table)-1]
		p256SelectAffine(&got, &table, idx)
		if got != want || table != original {
			t.Fatalf("table selection mismatch at index %d", idx)
		}
	}
}
func Measure(b *testing.B) {
	table := inputs()
	var out p256AffinePoint
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256SelectAffine(&out, &table, i%len(table)+1)
	}
}
