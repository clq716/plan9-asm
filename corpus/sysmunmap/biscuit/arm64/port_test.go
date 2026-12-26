//go:build linux && (arm64 || plan9_record)

package target

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(addr unsafe.Pointer, n uintptr)

const (
	portPage = 65536 // a multiple of every page size in use
	portRW   = syscall.PROT_READ | syscall.PROT_WRITE
	portAnon = syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS
	portKeep = 0x100000 // MAP_FIXED_NOREPLACE
)

// portArea is an address where neither the kernel nor the Go runtime puts
// anything, so that nobody else maps memory in the holes that the tests make.
var portArea = unsafe.Add(unsafe.Pointer(nil), 1<<37)

func portMmap(t testing.TB, at unsafe.Pointer, pages int, flags uintptr) unsafe.Pointer {
	p, _, e := syscall.RawSyscall6(syscall.SYS_MMAP, uintptr(at), uintptr(pages)*portPage, portRW, portAnon|flags, ^uintptr(0), 0)
	if e != 0 {
		t.Fatal(e)
	}
	return unsafe.Add(unsafe.Pointer(nil), p)
}

func refMunmap(addr unsafe.Pointer, n uintptr) syscall.Errno {
	_, _, e := syscall.RawSyscall(syscall.SYS_MUNMAP, uintptr(addr), n, 0)
	return e
}

// portMapped reports for every page whether it is mapped; msync fails with ENOMEM
// on a page that is not.
func portMapped(base unsafe.Pointer, pages int) []bool {
	m := make([]bool, pages)
	for i := range m {
		_, _, e := syscall.RawSyscall(syscall.SYS_MSYNC, uintptr(base)+uintptr(i)*portPage, portPage, 1)
		m[i] = e == 0
	}
	return m
}

// portCrash calls fn and reports whether it died with a nil pointer panic.
func portCrash(fn portFn, addr unsafe.Pointer, n uintptr) (crashed bool) {
	defer func() {
		if e, ok := recover().(runtime.Error); ok {
			crashed = e.Error() == "runtime error: invalid memory address or nil pointer dereference"
		}
	}()
	fn(addr, n)
	return false
}

func TestPort(t *testing.T) {
	const pages = 8
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		area := portMmap(t, portArea, pages, portKeep)
		defer refMunmap(area, pages*portPage)

		// Exactly the given pages disappear; a length is rounded up to pages, and
		// pages that are not mapped are no error.
		for from := 0; from < pages; from++ {
			for to := from + 1; to <= pages; to++ {
				for _, less := range []int{0, 1, 3000} {
					portMmap(t, area, pages, syscall.MAP_FIXED)
					c := rec.Case(im.Name, "range", from, to, less)
					addr, n := unsafe.Add(area, from*portPage), uintptr((to-from)*portPage-less)
					im.Fn(addr, n)
					got := portMapped(area, pages)
					for i, m := range got {
						if m != (i < from || i >= to) {
							t.Fatalf("%s: pages %d to %d less %d bytes: page %d mapped = %v", im.Name, from, to, less, i, m)
						}
					}
					if less == 0 {
						im.Fn(addr, n)
					}
					c.Out(got)
				}
			}
		}

		// Every error of the kernel ends in the deliberate crash.
		portMmap(t, area, pages, syscall.MAP_FIXED)
		for _, x := range []struct {
			what string
			addr unsafe.Pointer
			n    uintptr
		}{
			{"zero length", area, 0},
			{"unaligned address", unsafe.Add(area, 1), portPage},
			{"length 2^63", area, 1 << 63},
			{"length 2^64-1", area, ^uintptr(0)},
			{"kernel address", unsafe.Add(unsafe.Pointer(nil), -1<<47), portPage},
		} {
			c := rec.Case(im.Name, x.what)
			crashed := portCrash(im.Fn, x.addr, x.n)
			if !crashed || refMunmap(x.addr, x.n) != syscall.EINVAL {
				t.Fatalf("%s %s: no crash", im.Name, x.what)
			}
			c.Out(crashed, portMapped(area, pages))
		}

		// With hackmode the jump target returns to the caller and nothing is
		// unmapped.
		for _, mode := range []uintptr{1, 1 << 40, 1 << 63, 0} {
			c := rec.Case(im.Name, "hackmode", mode)
			hackmode = mode
			im.Fn(area, portPage)
			hackmode = 0
			got := portMapped(area, pages)
			if got[0] != (mode != 0) {
				t.Fatalf("%s: hackmode %#x: mapped = %v", im.Name, mode, got[0])
			}
			c.Out(got)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	area := portMmap(b, portArea, 1, portKeep)
	defer refMunmap(area, portPage)
	run := func(fn portFn, N int) { // map and unmap one page
		for i := 0; i < N; i++ {
			portMmap(b, area, 1, syscall.MAP_FIXED)
			fn(area, portPage)
		}
	}
	golden.Bench(b, impls, "map+unmap", 0, run)
	golden.Ref(b, "go", "map+unmap", 0, func(N int) {
		run(func(addr unsafe.Pointer, n uintptr) { refMunmap(addr, n) }, N)
	})
}
