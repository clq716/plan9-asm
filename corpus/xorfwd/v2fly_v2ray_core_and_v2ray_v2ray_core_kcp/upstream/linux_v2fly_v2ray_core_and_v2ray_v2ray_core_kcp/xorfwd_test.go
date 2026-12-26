package kcp

import (
	"math/rand"
	"testing"
)

// Reference: upstream v2ray kcp xor.go plain Go loops.
func refFwd(x []byte) {
	for i := 4; i < len(x); i++ {
		x[i] ^= x[i-4]
	}
}

func refBkd(x []byte) {
	for i := len(x) - 1; i >= 4; i-- {
		x[i] ^= x[i-4]
	}
}

func TestXorfwd(t *testing.T) {
	rng := rand.New(rand.NewSource(2837206))
	for i := 0; i < 64; i++ {
		b := randBytes(rng, 16*(1+rng.Intn(5)))
		want := append([]byte{}, b...)
		refFwd(want)
		got := append([]byte{}, b...)
		xorfwd(got)
		if string(got) != string(want) {
			t.Fatalf("case %d: got %x want %x", i, got, want)
		}
	}
}


func randBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	r.Read(b)
	return b
}

func BenchmarkXorfwd(b *testing.B) {
	x := randBytes(rand.New(rand.NewSource(1)), 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorfwd(x)
	}
}

