//go:build arm64 || plan9_record

package bytestreamsplit

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte)

// refDecodeDouble is the definition: byte k of value i belongs to plane k.
func refDecodeDouble(dst, src []byte) {
	n := len(dst) / 8
	for i := 0; i < n; i++ {
		for k := 0; k < 8; k++ {
			dst[8*i+k] = src[k*n+i]
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(8)
		for _, n := range golden.Lens(100, 127, 128, 129, 255, 257) { // values
			for k := 0; k < 4; k++ { // all four combinations of page placements
				src, dst := golden.Place[byte](k, 8*n), golden.Place[byte](k/2, 8*n)
				golden.Fill(rng, src)
				want := make([]byte, 8*n)
				refDecodeDouble(want, src)
				c := rec.Case(im.Name, fmt.Sprint("n", n), src)
				im.Fn(dst, src)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

// goDecodeDouble is the fastest plain Go version that was tried.
func goDecodeDouble(dst, src []byte) {
	n := len(dst) / 8
	s0 := src[0*n:][:n]
	s1 := src[1*n:][:n]
	s2 := src[2*n:][:n]
	s3 := src[3*n:][:n]
	s4 := src[4*n:][:n]
	s5 := src[5*n:][:n]
	s6 := src[6*n:][:n]
	s7 := src[7*n:][:n]
	for i, x := range s0 {
		binary.LittleEndian.PutUint64(dst[8*i:], uint64(x)|uint64(s1[i])<<8|uint64(s2[i])<<16|uint64(s3[i])<<24|uint64(s4[i])<<32|uint64(s5[i])<<40|uint64(s6[i])<<48|uint64(s7[i])<<56)
	}
}

func TestPortGo(t *testing.T) {
	src, dst, want := make([]byte, 8*33), make([]byte, 8*33), make([]byte, 8*33)
	golden.Fill(golden.NewRand(2), src)
	refDecodeDouble(want, src)
	goDecodeDouble(dst, src)
	if d := golden.Diff(dst, want); d != "" {
		t.Fatal(d)
	}
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 15, 31, 63, 128, 1000, 16384, 20000} {
		src, dst := make([]byte, 8*n), make([]byte, 8*n)
		golden.Fill(golden.NewRand(1), src)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				goDecodeDouble(dst, src)
			}
		})
	}
}
