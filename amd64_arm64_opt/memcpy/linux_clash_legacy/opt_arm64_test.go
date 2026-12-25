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
	upstream "plan9asm/amd64_arm64_opt/memcpy/linux_clash_legacy/upstream"
)

type optFn = func(dst, src uintptr, n uintptr) (fault uintptr, sig int32)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMemcpy)},
	{Name: "opt", Need: "sve", Fn: memcpy},
}

func addr(b []byte) uintptr { return uintptr(unsafe.Pointer(unsafe.SliceData(b))) }

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(n int, d, s []byte) {
			check.Fill(rng, s)
			c := rec.Case(im.Name, fmt.Sprint("n", n/8*8), s)
			_, sig := im.Fn(addr(d), addr(s), uintptr(n))
			if !bytes.Equal(d, s) || sig != 0 {
				t.Fatalf("%s n=%d: signal %d %s", im.Name, n, sig, check.Diff(d, s))
			}
			c.Out(d, sig)
			runtime.KeepAlive(d)
			runtime.KeepAlive(s)
		}
		for _, n := range check.Lens(260, 319, 320, 321, 500, 511, 512, 513, 1000, 1024, 4096, 5000, 70000) {
			for k := 0; k < 4; k++ {
				one(n, check.Place[byte](k, n), check.Place[byte](k/2, n))
			}
			one(n, check.Off[byte](0, n), check.Off[byte](48, n))
			one(n, check.Off[byte](n%16, n), check.Off[byte](n*5%16, n))
		}
	})
}

// If an access faults at address p, everything before p-16 has to be copied:
// CopyIn, CopyOut and Copy rely on it to finish the copy up to p.
func TestFault(t *testing.T) {
	const page = 65536 // also covers kernels with pages of 64 KB
	m, err := syscall.Mmap(-1, 0, 4*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(m)
	if err := syscall.Mprotect(m[page:2*page], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	limit := addr(m) + page // the first address that cannot be accessed
	good := m[2*page:]
	defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		for before := 0; before < 200; before++ { // accessible bytes
			for k := 0; k < 4; k++ {
				n, off := before+1+rng.IntN(100), rng.IntN(16)
				if k&1 != 0 {
					off = (int(limit) - before) & 15 // aligned alike
				}
				near, far := m[page-before:page:page], good[off:off+n]
				check.Fill(rng, near)
				check.Fill(rng, far)
				want := bytes.Clone(near)
				d, s := addr(far), limit-uintptr(before)
				if k >= 2 { // the destination faults
					d, s = s, d
					want = bytes.Clone(far[:before])
				}
				p := faultAddress(func() { im.Fn(d, s, uintptr(n)) })
				if p != limit {
					t.Fatalf("%s n=%d with %d accessible bytes, case %d: fault at %#x, want %#x", im.Name, n, before, k, p, limit)
				}
				got := far
				if k >= 2 {
					got = near
				}
				if done := max(before-16, 0); !bytes.Equal(got[:done], want[:done]) {
					t.Fatalf("%s n=%d with %d accessible bytes, case %d: not copied up to 16 bytes before the fault: %s", im.Name, n, before, k, check.Diff(got[:done], want[:done]))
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
	run := func(label string, n int, d, s []byte) {
		check.Bench(b, impls, label, n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(addr(d), addr(s), uintptr(n))
			}
		})
	}
	for _, n := range []int{8, 16, 31, 64, 200, 1024, 4096, 65536} {
		run(fmt.Sprint("n=", n), n, check.Off[byte](0, n), check.Off[byte](0, n))
	}
	for _, n := range []int{200, 4096} {
		run(fmt.Sprint("aligned8/n=", n), n, check.Off[byte](8, n), check.Off[byte](0, n))
		run(fmt.Sprint("unaligned/n=", n), n, check.Off[byte](3, n), check.Off[byte](14, n))
	}
	for _, m := range []int{16, 64, 256} { // changing lengths, branches are not predictable
		rng := check.NewRand(3)
		d, s := check.Off[byte](0, 512), check.Off[byte](0, 512)
		var n [4096]uint16
		for i := range n {
			n[i] = uint16(1 + rng.IntN(m))
		}
		check.Bench(b, impls, fmt.Sprint("n=1..", m), m/2, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(addr(d)+uintptr(i%2*8), addr(s)+uintptr(i%4*8), uintptr(n[i%4096]))
			}
		})
	}
}
