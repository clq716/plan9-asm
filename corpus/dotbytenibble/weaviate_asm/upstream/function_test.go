package asm

import "testing"

func TestImpl_dotByteNibbleAVX2Asm(t *testing.T) {
	Require_dotByteNibbleAVX2Asm(t)
	Check_dotByteNibbleAVX2Asm(t)
}
func BenchmarkImpl_dotByteNibbleAVX2Asm(b *testing.B) {
	Require_dotByteNibbleAVX2Asm(b)
	Measure_dotByteNibbleAVX2Asm(b)
}

func TestImpl_dotByteNibbleVNNI512Asm(t *testing.T) {
	Require_dotByteNibbleVNNI512Asm(t)
	Check_dotByteNibbleVNNI512Asm(t)
}
func BenchmarkImpl_dotByteNibbleVNNI512Asm(b *testing.B) {
	Require_dotByteNibbleVNNI512Asm(b)
	Measure_dotByteNibbleVNNI512Asm(b)
}
