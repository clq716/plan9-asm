package matfuncs

import "testing"

func TestImpl_MulConstAVX64(t *testing.T) {
	Require_MulConstAVX64(t)
	Check_MulConstAVX64(t)
}
func BenchmarkImpl_MulConstAVX64(b *testing.B) {
	Require_MulConstAVX64(b)
	Measure_MulConstAVX64(b)
}

func TestImpl_MulConstSSE64(t *testing.T) {
	Require_MulConstSSE64(t)
	Check_MulConstSSE64(t)
}
func BenchmarkImpl_MulConstSSE64(b *testing.B) {
	Require_MulConstSSE64(b)
	Measure_MulConstSSE64(b)
}
