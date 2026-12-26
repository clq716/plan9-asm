// Adapted from emmansun/gmsm/src/internal/sm2ec/adx_vectors_test.go.
package sm2ec

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

type p256Element [4]uint64

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		var raw [32]byte
		rng.Read(raw[:])
		if i == 0 {
			for j := range raw {
				raw[j] = byte(j)
			}
		}
		original := raw
		var got, want p256Element
		for j := range want {
			want[j] = binary.BigEndian.Uint64(raw[24-8*j:])
		}
		p256BigToLittle(&got, &raw)
		if got != want || original != raw {
			t.Fatalf("case %d, got %x, want %x", i, got, want)
		}
	}
}
func Measure(b *testing.B) {
	var out p256Element
	var raw [32]byte
	for j := range raw {
		raw[j] = byte(j)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256BigToLittle(&out, &raw)
	}
}
