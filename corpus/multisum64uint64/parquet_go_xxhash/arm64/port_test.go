//go:build arm64 || plan9_record

package xxhash

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portKey = uint64

type portFn = func(h []uint64, v []portKey) int

const (
	portPrime1 uint64 = 0x9E3779B185EBCA87
	portPrime2 uint64 = 0xC2B2AE3D27D4EB4F
	portPrime3 uint64 = 0x165667B19E3779F9
	portPrime4 uint64 = 0x85EBCA77C2B2AE63
	portPrime5 uint64 = 0x27D4EB2F165667C5
)

func portAvalanche(h uint64) uint64 {
	h = (h ^ h>>33) * portPrime2
	h = (h ^ h>>29) * portPrime3
	return h ^ h>>32
}

// refHash is XXH64 with seed 0 of the little-endian bytes of one key.
func refHash(v portKey) uint64 {
	k := bits.RotateLeft64(v*portPrime2, 31) * portPrime1
	return portAvalanche(bits.RotateLeft64((portPrime5+8)^k, 27)*portPrime1 + portPrime4)
}

func refMultiSum(h []uint64, v []portKey) int {
	n := min(len(h), len(v))
	h, v = h[:n], v[:n]
	for i := range v {
		h[i] = refHash(v[i])
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, h []uint64, v []portKey) {
	t.Helper()
	want := append([]uint64(nil), h...) // elements past the shorter length keep their value
	wantN := refMultiSum(want, v)
	c := rec.Case(im.Name, group, v, h)
	n := im.Fn(h, v)
	if d := golden.Diff(h, want); d != "" || n != wantN {
		t.Fatalf("%s %s len(h)=%d len(v)=%d: returned %d, want %d; %s", im.Name, group, len(h), len(v), n, wantN, d)
	}
	c.Out(h, n)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(100, 127, 128, 129, 255, 256, 257, 1000) {
			for k := 0; k < 4; k++ {
				v := golden.Place[portKey](k, n)
				portFill(rng, v, k)
				hn := n
				if k >= 2 { // the shorter slice decides
					hn = max(0, n+(rng.IntN(20)-10))
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), golden.Place[uint64](k+1, hn), v)
			}
		}
	})
}

// TestPortInPlace hashes a slice into itself.
func TestPortInPlace(t *testing.T) {
	rec := golden.Open(t, "inplace")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(5, 16, 40, 63, 64, 65, 100) {
			v := golden.Place[uint64](n, n)
			golden.Fill(rng, v)
			want := make([]uint64, n)
			refMultiSum(want, v)
			c := rec.Case(im.Name, fmt.Sprint("n", n), v)
			if got := im.Fn(v, v); got != n {
				t.Fatalf("%s n=%d: returned %d", im.Name, n, got)
			}
			if d := golden.Diff(v, want); d != "" {
				t.Fatalf("%s n=%d: %s", im.Name, n, d)
			}
			c.Out(v)
		}
	})
}

// TestPortKnown checks refHash, which is written for one key size, against the generic
// code in refBytes, and that against published digests.
func TestPortKnown(t *testing.T) {
	for in, want := range map[string]uint64{"": 0xef46db3751d8e999, "a": 0xd24ec4f1a98c6e5b, "asdf": 0x415872f599cea71e} {
		if got := refBytes([]byte(in)); got != want {
			t.Fatalf("refBytes(%q) = %#x, want %#x", in, got, want)
		}
	}
	rng := golden.NewRand(3)
	v := make([]portKey, 64)
	for k := 0; k < 4; k++ {
		portFill(rng, v, k)
		for _, x := range v {
			if got, want := refHash(x), refBytes(portBytes(x)); got != want {
				t.Fatalf("refHash(%v) = %#x, want %#x", x, got, want)
			}
		}
	}
}

// refBytes is the generic XXH64 for inputs of less than 32 bytes.
func refBytes(b []byte) uint64 {
	word := func(n int) (x uint64) {
		for i := n - 1; i >= 0; i-- {
			x = x<<8 | uint64(b[i])
		}
		b = b[n:]
		return x
	}
	h := portPrime5 + uint64(len(b))
	for len(b) >= 8 {
		h ^= bits.RotateLeft64(word(8)*portPrime2, 31) * portPrime1
		h = bits.RotateLeft64(h, 27)*portPrime1 + portPrime4
	}
	for len(b) >= 4 {
		h ^= word(4) * portPrime1
		h = bits.RotateLeft64(h, 23)*portPrime2 + portPrime3
	}
	for len(b) > 0 {
		h ^= word(1) * portPrime5
		h = bits.RotateLeft64(h, 11) * portPrime1
	}
	return portAvalanche(h)
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 8, 32, 100, 512, 16384} {
		h, v := make([]uint64, n), make([]portKey, n)
		portFill(golden.NewRand(2), v, 0)
		label, bytes := fmt.Sprint("n=", n), n*len(portBytes(v[0]))
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(h, v)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refMultiSum(h, v)
			}
		})
	}
}
