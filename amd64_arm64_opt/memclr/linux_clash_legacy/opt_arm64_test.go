package safecopy

import (
	"bytes"
	"fmt"
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/memclr/linux_clash_legacy/upstream"
)

type optFn = func(ptr uintptr, n uintptr) (fault uintptr, sig int32)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMemclr)},
	{Name: "opt", Need: "sve", Fn: memclr},
}

func addr(b []byte) uintptr { return uintptr(unsafe.Pointer(unsafe.SliceData(b))) }

// check.Place and check.Off surround the buffer with inaccessible pages and guard bytes.
func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		one := func(n int, d []byte) {
			c := rec.Case(im.Name, fmt.Sprint("n", n/8*8), n)
			_, sig := im.Fn(addr(d), uintptr(n))
			if i := bytes.IndexFunc(d, func(r rune) bool { return r != 0 }); i >= 0 || sig != 0 {
				t.Fatalf("%s n=%d: signal %d, byte %d is %#x", im.Name, n, sig, i, d[max(i, 0)])
			}
			c.Out(d, sig)
			runtime.KeepAlive(d)
		}
		for _, n := range check.Lens(330, 383, 384, 385, 500, 511, 512, 513, 1000, 1024, 4096, 5000) {
			one(n, check.Place[byte](0, n))
			one(n, check.Place[byte](1, n))
			one(n, check.Off[byte]((n*7)%64, n))
		}
		one(1<<20+100, check.Off[byte](7, 1<<20+100))
	})
}

// If a store faults at address p, everything before p-16 has to be cleared:
// ZeroOut relies on it to finish the work up to p.
func TestFault(t *testing.T) {
	const page = 65536 // also covers kernels with pages of 64 KB
	m, err := syscall.Mmap(-1, 0, 2*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(m)
	if err := syscall.Mprotect(m[page:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	limit := addr(m) + page // the first address that cannot be accessed
	defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		for before := 0; before < 400; before++ { // accessible bytes
			for k := 0; k < 2; k++ {
				n := before + 1 + rng.IntN(500)
				near := m[page-before : page : page]
				for i := range near {
					near[i] = 0xdb
				}
				p := faultAddress(func() { im.Fn(limit-uintptr(before), uintptr(n)) })
				if p != limit {
					t.Fatalf("%s n=%d with %d accessible bytes: fault at %#x, want %#x", im.Name, n, before, p, limit)
				}
				for i := 0; i < before-16; i++ {
					if near[i] != 0 {
						t.Fatalf("%s n=%d with %d accessible bytes: byte %d was not cleared", im.Name, n, before, i)
					}
				}
			}
		}
	})
}

func faultAddress(f func()) (p uintptr) {
	defer func() {
		if e, ok := recover().(interface{ Addr() uintptr }); ok {
			p = e.Addr()
		}
	}()
	f()
	return
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, n int, d []byte) {
		check.Bench(b, impls, label, n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(addr(d), uintptr(n))
			}
		})
	}
	for _, n := range []int{8, 16, 31, 64, 200, 1024, 4096, 65536} {
		run(fmt.Sprint("n=", n), n, check.Off[byte](0, n))
	}
	for _, n := range []int{200, 4096} {
		run(fmt.Sprint("unaligned/n=", n), n, check.Off[byte](5, n))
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
				fn(addr(d)+uintptr(i%4*8), uintptr(n[i%4096]))
			}
		})
	}
	const total = 16 << 20 // memory that is not in the L2 cache
	buf := make([]byte, total+4096)
	for i := range buf {
		buf[i] = 1
	}
	buf = buf[-addr(buf)&4095:]
	check.Bench(b, impls, "cold/n=4096", 4096, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(addr(buf)+uintptr(i*4096&(total-1)), 4096)
		}
	})
}
