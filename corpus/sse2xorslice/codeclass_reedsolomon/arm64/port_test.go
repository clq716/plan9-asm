//go:build arm64 || plan9_record

package reedsolomon

import (
	"bytes"
	"crypto/subtle"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(in, out []byte)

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

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, in, out []byte) {
	t.Helper()
	n := len(in) &^ 15 // the caller finishes the rest
	want := bytes.Clone(out)
	refXor(want[:n], bytes.Clone(in[:n]), bytes.Clone(out[:n]))
	c := rec.Case(im.Name, group, in, out)
	im.Fn(in, out)
	if d := golden.Diff(out, want); d != "" {
		t.Fatalf("%s %s n=%d: %s", im.Name, group, len(in), d)
	}
	c.Out(out)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(290, 383, 384, 385, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 6; k++ {
				in, out := golden.Place[byte](k, n), golden.Place[byte](k/2, n)
				if k > 3 { // out ends with the last whole block, or is longer than in
					out = golden.Place[byte](k, (n&^15)+(k-4)*(n%16+9))
				}
				golden.Fill(rng, in)
				golden.Fill(rng, out)
				if k == 3 { // every bit of the result is set
					for i := range in {
						out[i] = ^in[i]
					}
				}
				portRun(t, rec, im, fmt.Sprint("n", n), in, out)
			}
		}
	})
}

// TestPortAlias xors a slice with itself.
func TestPortAlias(t *testing.T) {
	rec := golden.Open(t, "alias")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{1, 15, 16, 31, 33, 64, 100, 128, 255, 300} {
			v := golden.Place[byte](n, n)
			golden.Fill(rng, v)
			portRun(t, rec, im, fmt.Sprint("n", n), v, v)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{16, 48, 240, 1024, 65536} {
		dst, x := make([]byte, n), make([]byte, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(x, dst)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refXorWords(dst, x, dst)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				subtle.XORBytes(dst, x, dst)
			}
		})
	}
}
