//go:build arm64 || plan9_record

package xor

import (
	"bytes"
	"crypto/subtle"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src0, src1 []byte)

// refXor is the definition.
func refXor(dst, a, b []byte) {
	for i := range dst {
		dst[i] = a[i] ^ b[i]
	}
}

// refXorWords is the fastest plain Go version.
func refXorWords(dst, a, b []byte) {
	i := 0
	if n := len(dst) / 8; n > 0 {
		d := unsafe.Slice((*uint64)(unsafe.Pointer(&dst[0])), n)
		x := unsafe.Slice((*uint64)(unsafe.Pointer(&a[0])), n)[:len(d)]
		y := unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), n)[:len(d)]
		for i := range d {
			d[i] = x[i] ^ y[i]
		}
		i = n * 8
	}
	refXor(dst[i:], a[i:], b[i:])
}

// portAligned returns a buffer aligned to 16 bytes, as the amd64 original needs
// it for src1: at the start of a page, or at the end of one if n allows it.
func portAligned(k, n int) []byte {
	if n%16 != 0 {
		k = 1
	}
	return golden.Place[byte](k, n)
}

// portRun calls im and checks everything it may write. The other slices may be longer.
func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, dst, a, b []byte) {
	t.Helper()
	n := len(a)
	want := bytes.Clone(dst)
	refXor(want[:n], bytes.Clone(a), bytes.Clone(b))
	c := rec.Case(im.Name, group, dst, a, b)
	im.Fn(dst, a, b)
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s %s n=%d: %s", im.Name, group, n, d)
	}
	c.Out(dst)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(260, 383, 384, 385, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 4; k++ {
				dst, a, b := golden.Place[byte](k, n+k), golden.Place[byte](k/2, n), portAligned(k+1, n+k)
				golden.Fill(rng, dst)
				golden.Fill(rng, a)
				golden.Fill(rng, b)
				if k == 3 { // every bit of the result is set
					for i := range a {
						b[i] = ^a[i]
					}
				}
				portRun(t, rec, im, fmt.Sprint("n", n), dst, a, b)
			}
		}
	})
}

// TestPortAlias passes the same buffer more than once.
func TestPortAlias(t *testing.T) {
	rec := golden.Open(t, "alias")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{1, 7, 8, 15, 16, 31, 33, 64, 100, 128, 255, 300} {
			for k, name := range []string{"dst is a", "dst is b", "a is b", "all the same"} {
				v, w := portAligned(k, n), portAligned(k+1, n)
				golden.Fill(rng, v)
				golden.Fill(rng, w)
				switch k {
				case 0:
					portRun(t, rec, im, name, v, v, w)
				case 1:
					portRun(t, rec, im, name, w, v, w)
				case 2:
					portRun(t, rec, im, name, v, w, w)
				case 3:
					portRun(t, rec, im, name, w, w, w)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 24, 100, 1024, 65536} {
		dst, x, y := make([]byte, n), make([]byte, n), portAligned(1, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		golden.Fill(rng, y)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, x, y)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refXorWords(dst, x, y)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				subtle.XORBytes(dst, x, y)
			}
		})
	}
}
