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

type portFn = func(dst []byte, src [][]byte)

// refMatrix is the definition.
func refMatrix(dst []byte, src [][]byte) {
	for i := range dst {
		var x byte
		for _, s := range src {
			x ^= s[i]
		}
		dst[i] = x
	}
}

// refMatrixWords is the fastest plain Go version, one source after the other.
func refMatrixWords(dst []byte, src [][]byte) {
	copy(dst, src[0])
	for _, s := range src[1:] {
		n := len(dst) / 8
		d := unsafe.Slice((*uint64)(unsafe.Pointer(&dst[0])), n)
		w := unsafe.Slice((*uint64)(unsafe.Pointer(&s[0])), n)[:len(d)]
		for i := range d {
			d[i] ^= w[i]
		}
		for i := n * 8; i < len(dst); i++ {
			dst[i] ^= s[i]
		}
	}
}

// portSources returns k sources of n bytes. Every third one is longer.
func portSources(place, n, k int) [][]byte {
	src := make([][]byte, k)
	for j := range src {
		src[j] = golden.Place[byte](place+j, n+j%3/2*j)
	}
	return src
}

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, dst []byte, src [][]byte) {
	t.Helper()
	want := make([]byte, len(dst))
	refMatrix(want, src)
	in := []any{dst}
	for _, s := range src {
		in = append(in, s)
	}
	c := rec.Case(im.Name, group, in...)
	im.Fn(dst, src)
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s %s n=%d sources=%d: %s", im.Name, group, len(dst), len(src), d)
	}
	c.Out(dst)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(260, 383, 384, 385, 511, 512, 513, 1000, 4096)[1:] {
			for r, k := range []int{2, 3, 4 + n%7} {
				dst, src := golden.Place[byte](n/2+r, n), portSources(n+r, n, k)
				for _, s := range src {
					golden.Fill(rng, s)
				}
				portRun(t, rec, im, fmt.Sprint("n", n), dst, src)
			}
		}
	})
}

// TestPortAlias uses one of the sources as the destination.
func TestPortAlias(t *testing.T) {
	rec := golden.Open(t, "alias")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{1, 8, 15, 33, 64, 100, 128, 300, 520} {
			for k := 0; k < 4; k++ {
				src := make([][]byte, 4)
				for j := range src {
					src[j] = golden.Place[byte](n+j, n)
					golden.Fill(rng, src[j])
				}
				portRun(t, rec, im, fmt.Sprint("dst is source ", k), src[k], append([][]byte{bytes.Clone(src[0])}, src...))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, c := range [][2]int{{24, 3}, {100, 5}, {1024, 2}, {1024, 5}, {4096, 10}, {65536, 5}} {
		n, k := c[0], c[1]
		dst, src := make([]byte, n), make([][]byte, k)
		rng := golden.NewRand(1)
		for j := range src {
			src[j] = make([]byte, n)
			golden.Fill(rng, src[j])
		}
		label := fmt.Sprintf("n=%d,sources=%d", n, k)
		golden.Bench(b, impls, label, n*k, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, n*k, func(N int) {
			for i := 0; i < N; i++ {
				refMatrixWords(dst, src)
			}
		})
		golden.Ref(b, "std", label, n*k, func(N int) {
			for i := 0; i < N; i++ {
				subtle.XORBytes(dst, src[0], src[1])
				for _, s := range src[2:] {
					subtle.XORBytes(dst, dst, s)
				}
			}
		})
	}
}
