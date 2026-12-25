package rtmemmove

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/memmove/linux_golang_runtime_reading/upstream"
)

type optFn = func(to, from unsafe.Pointer, n uintptr)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMemmove)},
	{Name: "opt", Need: "sve", Fn: memmove},
}

// Separate buffers next to inaccessible pages, every length and changing alignment.
func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(260, 319, 320, 321, 500, 511, 512, 513, 1000, 1024, 4096, 5000, 70000) {
			for k := 0; k < 4; k++ {
				d, s := check.Place[byte](k, n), check.Place[byte](k/2, n)
				check.Fill(rng, s)
				c := rec.Case(im.Name, fmt.Sprint("n", n/8*8), s)
				im.Fn(unsafe.Pointer(unsafe.SliceData(d)), unsafe.Pointer(unsafe.SliceData(s)), uintptr(n))
				if !bytes.Equal(d, s) {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, check.Diff(d, s))
				}
				c.Out(d)
			}
		}
	})
}

// Overlapping buffers in both directions.
func TestOverlap(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		data := make([]byte, 1600)
		check.Fill(rng, data)
		for _, n := range check.Lens(34, 47, 48, 49, 63, 64, 65, 66, 95, 96, 97, 127, 128, 129, 130, 191, 192, 193, 256, 257, 300, 700) {
			for _, d := range []int{-700, -256, -129, -100, -65, -64, -63, -48, -33, -32, -31, -17, -16, -15, -9, -8, -7, -3, -1, 0, 1, 2, 5, 8, 9, 15, 16, 17, 24, 31, 32, 33, 40, 63, 64, 65, 80, 127, 128, 129, 255, 300} {
				if max(d, -d) > n+8 {
					continue
				}
				s := max(0, -d) + rng.IntN(64)
				b := check.Off[byte](0, s+n+max(d, 0))
				copy(b, data)
				want := bytes.Clone(b)
				copy(want[s+d:s+d+n], data[s:s+n])
				c := rec.Case(im.Name, fmt.Sprint("n", n/8*8), b)
				p := unsafe.Pointer(unsafe.SliceData(b))
				im.Fn(unsafe.Add(p, s+d), unsafe.Add(p, s), uintptr(n))
				if !bytes.Equal(b, want) {
					t.Fatalf("%s n=%d distance %d offset %d: %s", im.Name, n, d, s, check.Diff(b, want))
				}
				c.Out(b)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{8, 16, 31, 64, 100, 200, 1024, 4096, 65536} {
		d, s := check.Off[byte](0, n), check.Off[byte](0, n)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&d[0]), unsafe.Pointer(&s[0]), uintptr(n))
			}
		})
	}
	for _, n := range []int{200, 4096, 65536} {
		d, s := check.Off[byte](3, n), check.Off[byte](14, n)
		check.Bench(b, impls, fmt.Sprint("unaligned/n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&d[0]), unsafe.Pointer(&s[0]), uintptr(n))
			}
		})
	}
	for _, n := range []int{200, 4096} { // insert an element of 8 bytes
		s := check.Off[byte](0, n+8)
		check.Bench(b, impls, fmt.Sprint("insert/n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&s[8]), unsafe.Pointer(&s[0]), uintptr(n))
			}
		})
	}
	for _, m := range []int{16, 32, 64, 256} { // changing lengths, branches are not predictable
		rng := check.NewRand(3)
		d, s := check.Off[byte](0, 512), check.Off[byte](0, 512)
		var n [4096]uint16
		for i := range n {
			n[i] = uint16(1 + rng.IntN(m))
		}
		check.Bench(b, impls, fmt.Sprint("n=1..", m), m/2, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&d[i%8]), unsafe.Pointer(&s[i%16]), uintptr(n[i%4096]))
			}
		})
	}
}
