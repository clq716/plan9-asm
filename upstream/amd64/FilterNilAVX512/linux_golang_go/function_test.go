package scan

import (
	"math/rand"
	"testing"
)

const guardWord = uintptr(0x5a5a5a5a5a5a5a5a)

// refFilterNil is the compaction FilterNilAVX512 performs: the non-zero words
// of buf move to the front in order, the count is returned.
func refFilterNil(buf []uintptr) (want []uintptr, cnt int32) {
	for _, v := range buf {
		if v != 0 {
			want = append(want, v)
		}
	}
	return want, int32(len(want))
}

func TestFilterNilAVX512(t *testing.T) {
	// Frozen vector: 16 words, two 8-word vector steps.
	buf := []uintptr{0, 1, 0, 2, 3, 0, 0, 4, 5, 6, 7, 8, 0, 9, 10, 11}
	want := []uintptr{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	if cnt := FilterNilAVX512(&buf[0], int32(len(buf))); cnt != 11 {
		t.Fatalf("frozen vector: cnt = %d, want 11", cnt)
	}
	for i, v := range want {
		if buf[i] != v {
			t.Fatalf("frozen vector: buf[%d] = %#x, want %#x", i, buf[i], v)
		}
	}

	rng := rand.New(rand.NewSource(31))
	for _, n := range []int{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 64, 100, 257} {
		for iter := 0; iter < 8; iter++ {
			// n words plus a guard of 8 words behind them.
			buf := make([]uintptr, n+8)
			for i := range buf {
				buf[i] = guardWord
			}
			for i := 0; i < n; i++ {
				switch iter {
				case 0: // all zero
					buf[i] = 0
				case 1: // all non-zero
					buf[i] = uintptr(i + 1)
				default:
					if rng.Intn(2) == 0 {
						buf[i] = 0
					} else {
						buf[i] = uintptr(rng.Uint64()>>1) + 1
					}
				}
			}
			src := append([]uintptr(nil), buf[:n]...)
			want, wantCnt := refFilterNil(src)
			cnt := FilterNilAVX512(&buf[0], int32(n))
			if cnt != wantCnt {
				t.Fatalf("n=%d iter=%d: cnt = %d, want %d", n, iter, cnt, wantCnt)
			}
			for i, v := range want {
				if buf[i] != v {
					t.Fatalf("n=%d iter=%d: buf[%d] = %#x, want %#x", n, iter, i, buf[i], v)
				}
			}
			// Nothing may be written behind the n words.
			for i := n; i < len(buf); i++ {
				if buf[i] != guardWord {
					t.Fatalf("n=%d iter=%d: wrote past the end at %d", n, iter, i)
				}
			}
		}
	}
}

func BenchmarkFilterNilAVX512(b *testing.B) {
	rng := rand.New(rand.NewSource(32))
	buf := make([]uintptr, 256)
	for i := range buf {
		if rng.Intn(2) == 0 {
			buf[i] = uintptr(i + 1)
		}
	}
	b.SetBytes(int64(8 * len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		FilterNilAVX512(&buf[0], int32(len(buf)))
	}
}
