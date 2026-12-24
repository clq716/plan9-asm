package matfuncs

import "testing"

func TestImpl_MulConstAVX32(t *testing.T) {
	Require_MulConstAVX32(t)
	Check_MulConstAVX32(t)
}
func BenchmarkImpl_MulConstAVX32(b *testing.B) {
	Require_MulConstAVX32(b)
	Measure_MulConstAVX32(b)
}

func TestImpl_MulConstSSE32(t *testing.T) {
	Require_MulConstSSE32(t)
	Check_MulConstSSE32(t)
}
func BenchmarkImpl_MulConstSSE32(b *testing.B) {
	Require_MulConstSSE32(b)
	Measure_MulConstSSE32(b)
}
