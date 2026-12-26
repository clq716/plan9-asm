//go:build amd64 || arm64

package elliptic

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

func TestImplementation(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 67; i++ {
		var input [32]byte
		switch i {
		case 0:
			// All zero.
		case 1:
			for j := range input {
				input[j] = 0xff
			}
		case 2:
			for j := range input {
				input[j] = byte(j)
			}
		default:
			rng.Read(input[:])
		}
		original := input
		var want, got [4]uint64
		for j := range want {
			want[j] = binary.BigEndian.Uint64(input[24-8*j:])
		}
		p256BigToLittle(got[:], input[:])
		if got != want || input != original {
			t.Fatalf("case %d: got %x, want %x, input changed %t", i, got, want, input != original)
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	var input [32]byte
	for j := range input {
		input[j] = byte(j)
	}
	var out [4]uint64
	b.SetBytes(32)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256BigToLittle(out[:], input[:])
	}
}
