//go:build arm64 || plan9_record

package farm

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s []byte) uint64

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// The multiplier of the last round depends on the low byte of z.
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 8; k++ {
				p := golden.Place[byte](k, n)
				if k >= 6 {
					p = golden.Off[byte](2*k-11, n) // not aligned
				}
				golden.Fill(rng, p)
				if k == 2 || k == 3 {
					for i := range p {
						p[i] = byte(-(k & 1))
					}
				}
				want := refFingerprint64(p)
				c := rec.Case(im.Name, fmt.Sprint("n", n), p)
				got := im.Fn(p)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestKnown uses the examples from the documentation of FARM_FINGERPRINT in
// Google BigQuery.
func TestKnown(t *testing.T) {
	for in, want := range map[string]int64{
		"1footrue": -1541654101129638711, "2applefalse": 2794438866806483259, "3true": -4880158226897771312,
	} {
		if got := int64(refFingerprint64([]byte(in))); got != want {
			t.Errorf("reference %q: %d, want %d", in, got, want)
		}
		golden.Each(t, impls, func(im golden.Impl[portFn]) {
			if got := int64(im.Fn([]byte(in))); got != want {
				t.Errorf("%s %q: %d, want %d", im.Name, in, got, want)
			}
		})
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 6, 12, 24, 48, 100, 256, 1024, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFingerprint64(p)
			}
		})
	}
}
