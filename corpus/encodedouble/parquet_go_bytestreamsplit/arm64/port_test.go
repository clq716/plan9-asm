//go:build arm64 || plan9_record

package bytestreamsplit

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte)

// refEncodeDouble is the definition: byte k of value i belongs to plane k.
func refEncodeDouble(dst, src []byte) {
	n := len(dst) / 8
	for i := 0; i < n; i++ {
		for k := 0; k < 8; k++ {
			dst[k*n+i] = src[8*i+k]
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
				refEncodeDouble(want, src)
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

// goEncodeDouble is the fastest plain Go version that was tried.
func goEncodeDouble(dst, src []byte) {
	n := len(src) / 8
	d0 := dst[0*n:][:n]
	d1 := dst[1*n:][:n]
	d2 := dst[2*n:][:n]
	d3 := dst[3*n:][:n]
	d4 := dst[4*n:][:n]
	d5 := dst[5*n:][:n]
	d6 := dst[6*n:][:n]
	d7 := dst[7*n:][:n]
	for i := range d0 {
		x := binary.LittleEndian.Uint64(src[8*i:])
		d0[i] = byte(x)
		d1[i] = byte(x >> 8)
		d2[i] = byte(x >> 16)
		d3[i] = byte(x >> 24)
		d4[i] = byte(x >> 32)
		d5[i] = byte(x >> 40)
		d6[i] = byte(x >> 48)
		d7[i] = byte(x >> 56)
	}
}

func TestPortGo(t *testing.T) {
	src, dst, want := make([]byte, 8*33), make([]byte, 8*33), make([]byte, 8*33)
	golden.Fill(golden.NewRand(2), src)
	refEncodeDouble(want, src)
	goEncodeDouble(dst, src)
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
				goEncodeDouble(dst, src)
			}
		})
	}
}
