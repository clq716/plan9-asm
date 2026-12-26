package sparse

import "testing"

func TestImpl_gatherBitsAVX2(t *testing.T) {
	Require_gatherBitsAVX2(t)
	Check_gatherBitsAVX2(t)
}
func BenchmarkImpl_gatherBitsAVX2(b *testing.B) {
	Require_gatherBitsAVX2(b)
	Measure_gatherBitsAVX2(b)
}

func TestImpl_gatherBitsDefault(t *testing.T) {
	Require_gatherBitsDefault(t)
	Check_gatherBitsDefault(t)
}
func BenchmarkImpl_gatherBitsDefault(b *testing.B) {
	Require_gatherBitsDefault(b)
	Measure_gatherBitsDefault(b)
}
