package delta

import "testing"

const numMiniBlocks = 4
const blockSize = 128

func Check(t *testing.T) {

	for width := 0; width <= 64; width++ {
		for lane := 0; lane < blockSize; lane++ {
			var block [blockSize]int64
			if width != 0 {
				block[lane] = int64(uint64(1) << (width - 1))
			}
			var got, want [numMiniBlocks]byte
			want[lane/32] = byte(width)
			blockBitWidthsInt64AVX2(&got, &block)
			if got != want {
				t.Fatalf("width=%d lane=%d got=%v want=%v", width, lane, got, want)
			}
		}
	}

}
func Measure(b *testing.B) {
	var got [numMiniBlocks]byte
	var block [blockSize]int64
	for i := range block {
		block[i] = 1 << uint(i%31)
	}
	b.SetBytes(int64(1024))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blockBitWidthsInt64AVX2(&got, &block)
	}
}
