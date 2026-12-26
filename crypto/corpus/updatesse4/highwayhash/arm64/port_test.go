//go:build arm64 || plan9_record

package highwayhash

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *[16]uint64, msg []byte)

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

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		lens := []int{0, 1, 8, 16, 31} // less than a block: no change
		for n := 32; n <= 320; n += 32 {
			lens = append(lens, n)
		}
		for _, n := range append(lens, 1024, 4096) {
			for k := 0; k < 8; k++ {
				msg := golden.Place[byte](k, n)
				if k >= 6 {
					msg = golden.Off[byte](2*k-11, n) // not aligned
				}
				st := golden.New[[16]uint64](k)
				switch k {
				case 0, 1:
					golden.FillEdge(rng, st[:])
					golden.FillEdge(rng, msg)
				case 2: // carries through every lane
					for i := range st {
						st[i] = ^uint64(0)
					}
					for i := range msg {
						msg[i] = 0xff
					}
				default:
					golden.Fill(rng, st[:])
					golden.Fill(rng, msg)
				}
				want, quick := *st, *st
				refUpdate(&want, msg)
				updateGeneric(&quick, msg)
				if want != quick {
					t.Fatalf("references disagree at n=%d", n)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), st, msg)
				im.Fn(st, msg)
				if d := golden.Diff(st[:], want[:]); d != "" {
					t.Fatalf("%s n=%d k=%d: state %s", im.Name, n, k, d)
				}
				c.Out(st)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var st [16]uint64
	golden.Fill(golden.NewRand(2), st[:])
	for _, n := range []int{32, 64, 256, 1024, 65536} {
		msg := make([]byte, n)
		golden.Fill(golden.NewRand(3), msg)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&st, msg)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				updateGeneric(&st, msg)
			}
		})
		for who, fn := range portOther {
			golden.Ref(b, who, label, n, func(N int) {
				for i := 0; i < N; i++ {
					fn(&st, msg)
				}
			})
		}
	}
}
