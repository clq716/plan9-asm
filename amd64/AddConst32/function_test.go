package matfuncs

import "testing"

func TestImpl_AddConstAVX32(t *testing.T) {
	Require_AddConstAVX32(t)
	Check_AddConstAVX32(t)
}
func BenchmarkImpl_AddConstAVX32(b *testing.B) {
	Require_AddConstAVX32(b)
	Measure_AddConstAVX32(b)
}

func TestImpl_AddConstSSE32(t *testing.T) {
	Require_AddConstSSE32(t)
	Check_AddConstSSE32(t)
}
func BenchmarkImpl_AddConstSSE32(b *testing.B) {
	Require_AddConstSSE32(b)
	Measure_AddConstSSE32(b)
}
