package matfuncs

import "testing"

func TestImpl_DotProdAVX64(t *testing.T) { Require_DotProdAVX64(t); Check_DotProdAVX64(t) }
func BenchmarkImpl_DotProdAVX64(b *testing.B) {
	Require_DotProdAVX64(b)
	Measure_DotProdAVX64(b)
}

func TestImpl_DotProdSSE64(t *testing.T) { Require_DotProdSSE64(t); Check_DotProdSSE64(t) }
func BenchmarkImpl_DotProdSSE64(b *testing.B) {
	Require_DotProdSSE64(b)
	Measure_DotProdSSE64(b)
}
