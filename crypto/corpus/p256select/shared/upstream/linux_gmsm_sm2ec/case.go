// Adapted from emmansun/gmsm/src/internal/sm2ec/sm2p256_asm_test.go.
package sm2ec

import "testing"

type p256Element [4]uint64
type SM2P256Point struct{ x, y, z p256Element }
type p256Table [32]SM2P256Point

func inputs() (table p256Table) {
	for i := range table {
		n := uint64(i + 1)
		table[i] = SM2P256Point{
			x: p256Element{n, n + 1, n + 2, n + 3},
			y: p256Element{n + 4, n + 5, n + 6, n + 7},
			z: p256Element{n + 8, n + 9, n + 10, n + 11},
		}
	}
	return
}
func Check(t *testing.T) {
	t.Helper()
	table := inputs()
	original := table
	for idx := 0; idx <= len(table); idx++ {
		var want SM2P256Point
		if idx != 0 {
			want = original[idx-1]
		}
		got := original[len(table)-1]
		p256Select(&got, &table, idx, len(table))
		if got != want || table != original {
			t.Fatalf("table selection mismatch at index %d", idx)
		}
	}
}
func Measure(b *testing.B) {
	table := inputs()
	var out SM2P256Point
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256Select(&out, &table, i%len(table)+1, len(table))
	}
}
