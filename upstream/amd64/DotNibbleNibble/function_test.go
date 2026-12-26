package asm

import "testing"

func TestImpl_dotNibbleNibbleAVX2Asm(t *testing.T) {
	Require_dotNibbleNibbleAVX2Asm(t)
	Check_dotNibbleNibbleAVX2Asm(t)
}
func BenchmarkImpl_dotNibbleNibbleAVX2Asm(b *testing.B) {
	Require_dotNibbleNibbleAVX2Asm(b)
	Measure_dotNibbleNibbleAVX2Asm(b)
}

func TestImpl_dotNibbleNibbleVNNI512Asm(t *testing.T) {
	Require_dotNibbleNibbleVNNI512Asm(t)
	Check_dotNibbleNibbleVNNI512Asm(t)
}
func BenchmarkImpl_dotNibbleNibbleVNNI512Asm(b *testing.B) {
	Require_dotNibbleNibbleVNNI512Asm(b)
	Measure_dotNibbleNibbleVNNI512Asm(b)
}
