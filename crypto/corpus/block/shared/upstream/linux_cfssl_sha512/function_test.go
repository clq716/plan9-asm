//go:build amd64

package sha512

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestBlockGeneric(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	buf := make([]byte, 20*chunk+1)
	rng.Read(buf)
	for _, offset := range []int{0, 1} {
		for _, n := range []int{0, chunk - 1, chunk, chunk + 1, 2 * chunk, 3 * chunk, 20 * chunk} {
			msg := buf[offset : offset+n : offset+n]
			original := bytes.Clone(msg)
			var got digest
			got.Reset()
			want := got
			blockGeneric(&want, original)
			block(&got, msg)
			if got != want || !bytes.Equal(msg, original) {
				t.Fatalf("offset %d, length %d, got %x, want %x", offset, n, got.h, want.h)
			}
		}
	}
}

func BenchmarkBlock(b *testing.B) {
	var d digest
	d.Reset()
	msg := make([]byte, 20*chunk)
	rand.New(rand.NewSource(1)).Read(msg)
	b.SetBytes(int64(len(msg)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		block(&d, msg)
	}
}
