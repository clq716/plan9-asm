package runtime

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/check"
	upstream "plan9asm/corpus/memclrnoheappointers/golang_runtime_reading_runtime/arm64/upstream"
)

type optFn = func(ptr unsafe.Pointer, n uintptr)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMemclrNoHeapPointers)},
	{Name: "opt", Need: "sve", Fn: memclrNoHeapPointers},
}

// check.Place and check.Off surround the buffer with inaccessible pages and guard bytes.
func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		one := func(n int, d []byte) {
			c := rec.Case(im.Name, fmt.Sprint("n", n/8*8), n)
			im.Fn(unsafe.Pointer(unsafe.SliceData(d)), uintptr(n))
			for i, x := range d {
				if x != 0 {
					t.Fatalf("%s n=%d: byte %d is %#x", im.Name, n, i, x)
				}
			}
			c.Out(d)
		}
		for _, n := range check.Lens(260, 319, 320, 321, 500, 511, 512, 513, 1000, 1024, 4096, 5000, 70000) {
			one(n, check.Place[byte](0, n))
			one(n, check.Place[byte](1, n))
			for k := 0; k < 3; k++ {
				one(n, check.Off[byte]((n*7+k*23)%64, n))
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, al := range []int{0, 5} {
		for _, n := range []int{8, 16, 31, 64, 100, 200, 1024, 4096, 65536} {
			if al > 0 && n != 200 && n != 4096 {
				continue
			}
			d := check.Off[byte](al, n)
			check.Bench(b, impls, fmt.Sprint([]string{"", "unaligned/"}[min(al, 1)], "n=", n), n, func(fn optFn, N int) {
				for i := 0; i < N; i++ {
					fn(unsafe.Pointer(&d[0]), uintptr(n))
				}
			})
		}
	}
	for _, m := range []int{16, 64, 256} { // changing lengths, branches are not predictable
		rng := check.NewRand(3)
		d := check.Off[byte](0, 512)
		var n [4096]uint16
		for i := range n {
			n[i] = uint16(1 + rng.IntN(m))
		}
		check.Bench(b, impls, fmt.Sprint("n=1..", m), m/2, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&d[i%16]), uintptr(n[i%4096]))
			}
		})
	}
	const total = 16 << 20 // memory that is not in the L2 cache, as after a garbage collection
	buf := make([]byte, total+64)
	for i := range buf {
		buf[i] = 1
	}
	buf = buf[-uintptr(unsafe.Pointer(&buf[0]))&63:]
	for _, n := range []int{64, 256, 4096, 65536} {
		check.Bench(b, impls, fmt.Sprint("cold/n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(unsafe.Pointer(&buf[i*n&(total-1)]), uintptr(n))
			}
		})
	}
}
