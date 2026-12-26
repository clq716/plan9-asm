//go:build arm64 || plan9_record

package highwayhash

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(out []byte, state *[16]uint64)

// portOther lists existing arm64 implementations for the benchmarks.
var portOther = map[string]portFn{}

// refZipper permutes the 16 bytes of a pair of words.
func refZipper(lo, hi uint64) (uint64, uint64) {
	var in, out [16]byte
	binary.LittleEndian.PutUint64(in[:], lo)
	binary.LittleEndian.PutUint64(in[8:], hi)
	for i, from := range [16]int{3, 12, 2, 5, 14, 1, 15, 0, 11, 4, 10, 13, 9, 6, 8, 7} {
		out[i] = in[from]
	}
	return binary.LittleEndian.Uint64(out[:]), binary.LittleEndian.Uint64(out[8:])
}

// refUpdate follows the HighwayHash definition, one block at a time.
func refUpdate(s *[16]uint64, msg []byte) {
	v0, v1, mul0, mul1 := s[0:4], s[4:8], s[8:12], s[12:16]
	for ; len(msg) >= 32; msg = msg[32:] {
		for i := 0; i < 4; i++ {
			v1[i] += mul0[i] + binary.LittleEndian.Uint64(msg[8*i:])
			mul0[i] ^= (v1[i] & 0xffffffff) * (v0[i] >> 32)
			v0[i] += mul1[i]
			mul1[i] ^= (v0[i] & 0xffffffff) * (v1[i] >> 32)
		}
		for i := 0; i < 4; i += 2 {
			a, b := refZipper(v1[i], v1[i+1])
			v0[i], v0[i+1] = v0[i]+a, v0[i+1]+b
			a, b = refZipper(v0[i], v0[i+1])
			v1[i], v1[i+1] = v1[i]+a, v1[i+1]+b
		}
	}
}

// refReduce returns x mod x^128 + x^2 + x, where x is a 256-bit polynomial
// whose two top bits are ignored, one bit at a time.
func refReduce(x [4]uint64) (r0, r1 uint64) {
	r0, r1 = x[0], x[1]
	for i := 0; i < 126; i++ {
		if x[2+i/64]>>(i%64)&1 == 0 {
			continue
		}
		for _, k := range []int{i + 1, i + 2} { // x^(128+i) = x^(i+2) + x^(i+1)
			if k < 64 {
				r0 ^= 1 << k
			} else {
				r1 ^= 1 << (k - 64)
			}
		}
	}
	return
}

// refFinalize follows the HighwayHash definition.
func refFinalize(out []byte, s *[16]uint64) {
	for i := map[int]int{8: 4, 16: 6, 32: 10}[len(out)]; i > 0; i-- {
		var msg [32]byte
		for k := 0; k < 4; k++ {
			binary.LittleEndian.PutUint64(msg[8*k:], bits.RotateLeft64(s[(k+2)%4], 32))
		}
		refUpdate(s, msg[:])
	}
	var w [4]uint64
	v0, v1, mul0, mul1 := s[0:4], s[4:8], s[8:12], s[12:16]
	switch len(out) {
	case 8:
		w[0] = v0[0] + v1[0] + mul0[0] + mul1[0]
	case 16:
		w[0] = v0[0] + mul0[0] + v1[2] + mul1[2]
		w[1] = v0[1] + mul0[1] + v1[3] + mul1[3]
	case 32:
		for i := 0; i < 4; i += 2 {
			w[i], w[i+1] = refReduce([4]uint64{v0[i] + mul0[i], v0[i+1] + mul0[i+1], v1[i] + mul1[i], v1[i+1] + mul1[i+1]})
		}
	}
	for i := range out {
		out[i] = byte(w[i/8] >> (i % 8 * 8))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range []int{8, 16, 32} {
			for k := 0; k < 100; k++ {
				st := golden.New[[16]uint64](k)
				switch {
				case k < 2:
					for i := range st {
						st[i] = uint64(-k)
					}
				case k < 20:
					golden.FillEdge(rng, st[:])
				default:
					golden.Fill(rng, st[:])
				}
				want, quick := *st, *st
				sum, sum2 := make([]byte, n), make([]byte, n)
				refFinalize(sum, &want)
				finalizeGeneric(sum2, &quick)
				if want != quick || string(sum) != string(sum2) {
					t.Fatalf("references disagree at n=%d", n)
				}
				out := golden.Place[byte](k/2, n)
				if k >= 80 {
					out = golden.Off[byte](k-79, n) // not aligned
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), st, n)
				im.Fn(out, st)
				if d := golden.Diff(out, sum); d != "" {
					t.Fatalf("%s n=%d k=%d: digest %s", im.Name, n, k, d)
				}
				if d := golden.Diff(st[:], want[:]); d != "" {
					t.Fatalf("%s n=%d k=%d: state %s", im.Name, n, k, d)
				}
				c.Out(out, st)
			}
		}
	})
}

// TestKnown checks digests published in the upstream tests, for the key 00 01 ..
// 1f and the messages of 0 and 32 bytes 00 01 ...
func TestKnown(t *testing.T) {
	var in [32]byte
	for i := range in {
		in[i] = byte(i)
	}
	for _, v := range []struct {
		n    int
		want string
	}{
		{0, "536ec222de567a90"},
		{32, "fc80d5ecd964c9a0"},
		{0, "c7fe8f9d8f26ed0f6f3e097f765e5633"},
		{0, "f574c8c22a4844dd1f35c713730146d9ff1487b9ccbeaeb3f41d75453123da41"},
	} {
		golden.Each(t, impls, func(im golden.Impl[portFn]) {
			for who, fn := range map[string]portFn{im.Name: im.Fn, "reference": refFinalize} {
				var st [16]uint64
				initializeGeneric(&st, in[:])
				refUpdate(&st, in[:v.n])
				out := make([]byte, len(v.want)/2)
				fn(out, &st)
				if got := hex.EncodeToString(out); got != v.want {
					t.Errorf("%s: %s, want %s", who, got, v.want)
				}
			}
		})
	}
}

func BenchmarkPort(b *testing.B) {
	var st [16]uint64
	golden.Fill(golden.NewRand(2), st[:])
	var out [32]byte
	for _, n := range []int{8, 16, 32} {
		label := fmt.Sprint("out=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(out[:n], &st)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				finalizeGeneric(out[:n], &st)
			}
		})
		for who, fn := range portOther {
			golden.Ref(b, who, label, n, func(N int) {
				for i := 0; i < N; i++ {
					fn(out[:n], &st)
				}
			})
		}
	}
}
