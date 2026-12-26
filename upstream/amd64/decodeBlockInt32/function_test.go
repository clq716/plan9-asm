package delta

import "testing"

func TestImpl_decodeBlockInt32AVX2(t *testing.T) {
	Require_decodeBlockInt32AVX2(t)
	Check_decodeBlockInt32AVX2(t)
}
func BenchmarkImpl_decodeBlockInt32AVX2(b *testing.B) {
	Require_decodeBlockInt32AVX2(b)
	Measure_decodeBlockInt32AVX2(b)
}

func TestImpl_decodeBlockInt32Default(t *testing.T) {
	Require_decodeBlockInt32Default(t)
	Check_decodeBlockInt32Default(t)
}
func BenchmarkImpl_decodeBlockInt32Default(b *testing.B) {
	Require_decodeBlockInt32Default(b)
	Measure_decodeBlockInt32Default(b)
}
