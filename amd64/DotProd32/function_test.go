package matfuncs

import "testing"

func TestImpl_DotProdAVX32(t *testing.T) { Require_DotProdAVX32(t); Check_DotProdAVX32(t) }
func BenchmarkImpl_DotProdAVX32(b *testing.B) {
	Require_DotProdAVX32(b)
	Measure_DotProdAVX32(b)
}

func TestImpl_DotProdSSE32(t *testing.T) { Require_DotProdSSE32(t); Check_DotProdSSE32(t) }
func BenchmarkImpl_DotProdSSE32(b *testing.B) {
	Require_DotProdSSE32(b)
	Measure_DotProdSSE32(b)
}
