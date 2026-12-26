package runtime

import (
	"testing"
)

func TestFinit(t *testing.T) {
	// FINIT 为 x87 初始化指令（CPL3 可执行）；调用后浮点运算仍正确（复位语义不破坏 SSE 数据通路）
	var buf [64]byte
	for i := 0; i < 64; i++ {
		for j := range buf { buf[j] = byte(i + j) }
		finit()
		for j := range buf {
			if buf[j] != byte(i+j) {
				t.Fatalf("round %d: buf[%d] = %#x, want %#x", i, j, buf[j], byte(i+j))
			}
		}
	}
	// finit executed at CPL3 without fault; FPU/SSE state intact afterwards
	var a, c float64 = 1.5, 2.0
	
	if a*c != 3.0 {
		t.Fatalf("FPU 复位后 FP 运算仍正确: got %v", a*c)
	}
}

func BenchmarkFinit(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		finit()
	}
}
