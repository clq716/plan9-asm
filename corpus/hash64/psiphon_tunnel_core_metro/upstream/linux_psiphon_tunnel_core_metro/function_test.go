//go:build amd64 && gc && !purego && !noasm

package metro

import (
	"bytes"
	"testing"
)

func input(n int) []byte {
	p := make([]byte, n)
	for i := range p {
		p[i] = byte(31*i + 17)
	}
	return p
}

func TestHash64(t *testing.T) {
	p := input(4097)
	for _, seed := range []uint64{0, 1, 0x0123456789abcdef, ^uint64(0)} {
		if Hash64(nil, seed) != referenceHash64(nil, seed) {
			t.Fatalf("nil input, seed %x", seed)
		}
		for _, off := range []int{0, 1} {
			for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 255, 4096} {
				msg := p[off : off+n : off+n]
				orig := bytes.Clone(msg)
				want := referenceHash64(msg, seed)
				got := Hash64(msg, seed)
				if got != want || !bytes.Equal(msg, orig) {
					t.Fatalf("length %d, offset %d, seed %x, got %x, want %x", n, off, seed, got, want)
				}
			}
		}
	}
}

var hashResult uint64

func BenchmarkHash64(b *testing.B) {
	msg := input(1024)
	b.ReportAllocs()
	b.SetBytes(int64(len(msg)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hashResult = Hash64(msg, 1)
	}
}
