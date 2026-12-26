//go:build arm64 || plan9_record

package metro

import (
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(buffer string, seed uint64) uint64

// portString shares the bytes, so that the string touches the guard page too.
func portString(p []byte) string { return unsafe.String(unsafe.SliceData(p), len(p)) }

// refHash follows the description of MetroHash64: a 32-byte loop over four
// chained lanes, then one step each for 16, 8, 4, 2 and 1 remaining bytes.
func refHash(p []byte, seed uint64) uint64 {
	k := [4]uint64{0xD6D018F5, 0xA2AA033B, 0x62992FC1, 0x30BC5B29}
	word := func(n int) (w uint64) { // the next n bytes, little endian
		for i := n - 1; i >= 0; i-- {
			w = w<<8 | uint64(p[i])
		}
		p = p[n:]
		return w
	}
	ror := func(x uint64, n int) uint64 { return bits.RotateLeft64(x, -n) }
	h := (seed + k[2]) * k[0]
	if len(p) >= 32 {
		v := [4]uint64{h, h, h, h}
		for len(p) >= 32 {
			for i := range v {
				v[i] = ror(v[i]+word(8)*k[i], 29) + v[(i+2)%4]
			}
		}
		v[2] ^= ror((v[0]+v[3])*k[0]+v[1], 37) * k[1]
		v[3] ^= ror((v[1]+v[2])*k[1]+v[0], 37) * k[0]
		v[0] ^= ror((v[0]+v[2])*k[0]+v[3], 37) * k[1]
		v[1] ^= ror((v[1]+v[3])*k[1]+v[2], 37) * k[0]
		h += v[0] ^ v[1]
	}
	if len(p) >= 16 {
		a := ror(h+word(8)*k[2], 29) * k[3]
		b := ror(h+word(8)*k[2], 29) * k[3]
		a ^= ror(a*k[0], 21) + b
		b ^= ror(b*k[3], 21) + a
		h += b
	}
	for _, s := range [][2]int{{8, 55}, {4, 26}, {2, 48}, {1, 37}} {
		if len(p) >= s[0] {
			h += word(s[0]) * k[3]
			h ^= ror(h, s[1]) * k[1]
		}
	}
	h ^= ror(h, 28)
	h *= k[0]
	return h ^ ror(h, 29)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 6; k++ {
				p := golden.Place[byte](k, n)
				if k >= 4 {
					p = golden.Off[byte](2*k-5, n) // not aligned
				}
				golden.Fill(rng, p)
				seed := rng.Uint64()
				if k == 2 {
					for i := range p {
						p[i] = 0xff
					}
					seed = ^uint64(0)
				}
				want := refHash(p, seed)
				if got := refFast(p, seed); got != want {
					t.Fatalf("references disagree at n=%d: %#x and %#x", n, got, want)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), p, seed)
				got := im.Fn(portString(p), seed)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestKnown uses the test vectors of the MetroHash reference code.
func TestKnown(t *testing.T) {
	p := []byte("012345678901234567890123456789012345678901234567890123456789012")
	for seed, want := range []uint64{0xAD4B7006AE3D756B, 0xDFB8B9F41C480D3B} {
		if got := refHash(p, uint64(seed)); got != want {
			t.Errorf("reference seed %d: %#x, want %#x", seed, got, want)
		}
		golden.Each(t, impls, func(im golden.Impl[portFn]) {
			if got := im.Fn(portString(p), uint64(seed)); got != want {
				t.Errorf("%s seed %d: %#x, want %#x", im.Name, seed, got, want)
			}
		})
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 8, 15, 20, 64, 256, 1024, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(portString(p), 1)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFast(p, 1)
			}
		})
	}
}
