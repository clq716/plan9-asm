// Adapted from parquet-go/parquet-go/src/hashprobe/aeshash/aeshash_test.go for the isolated assembly entry.
package aeshash

import "testing"

// Reproduce the deterministic schedule in export_amd64_test.go.
func init() {
	for i := range aeskeysched {
		aeskeysched[i] = byte(i)
	}
}

func TestHash32(t *testing.T) {
	if !available {
		t.Skip("AES hash not supported on this platform")
	}

	h := Hash32(42, 1)

	expected := uintptr(0x5e6ec6d2d7f7e0a0)
	if h != expected {
		t.Errorf("want=%016x got=%016x", expected, h)
	}
}

func BenchmarkHash32(b *testing.B) {
	if !available {
		b.Skip("requires AES, SSSE3 and SSE4.1")
	}
	b.SetBytes(4)
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		Hash32(42, uintptr(j))
	}
}
