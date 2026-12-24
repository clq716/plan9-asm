package matfuncs

import "testing"

func TestImpl_AddConstAVX64(t *testing.T) {
	Require_AddConstAVX64(t)
	Check_AddConstAVX64(t)
}
func BenchmarkImpl_AddConstAVX64(b *testing.B) {
	Require_AddConstAVX64(b)
	Measure_AddConstAVX64(b)
}

func TestImpl_AddConstSSE64(t *testing.T) {
	Require_AddConstSSE64(t)
	Check_AddConstSSE64(t)
}
func BenchmarkImpl_AddConstSSE64(b *testing.B) {
	Require_AddConstSSE64(b)
	Measure_AddConstSSE64(b)
}
