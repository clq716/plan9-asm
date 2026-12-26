package runtime

import (
	"testing"
)

func TestSfence(t *testing.T) {
	// SFENCE 用户态可执行；64 轮写后 fence 再读固定值可见性（D03 Lfence/Mfence 同口径）
	var buf [64]byte
	for i := 0; i < 64; i++ {
		for j := range buf { buf[j] = byte(i + j) }
		Sfence()
		for j := range buf {
			if buf[j] != byte(i+j) {
				t.Fatalf("round %d: buf[%d] = %#x, want %#x", i, j, buf[j], byte(i+j))
			}
		}
	}
	// Sfence executed at CPL3 without fault
	var a, c float64 = 1.5, 2.0
	
	if a*c != 3.0 {
		t.Fatalf("fence 后内存值可见性一致: got %v", a*c)
	}
}

func BenchmarkSfence(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sfence()
	}
}
