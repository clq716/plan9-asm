package rtsecret

import "testing"

func TestSecretEraseRegisters(t *testing.T) {
	testProbeErase(t)
}

func BenchmarkSecretEraseRegisters(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		secretEraseRegisters()
	}
}
