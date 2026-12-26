//go:build linux && amd64

package target

import (
	"syscall"
	"testing"
	"unsafe"
)

const (
	munmapProtRW   = syscall.PROT_READ | syscall.PROT_WRITE
	munmapPrivAnon = syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS
	munmapFixed    = syscall.MAP_FIXED
)

func rawMunmap(addr unsafe.Pointer, n uintptr) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_MUNMAP, uintptr(addr), n, 0)
	return errno
}

func TestSysMunmap(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	p, err := syscall.Mmap(-1, 0, 2*4096, munmapProtRW, munmapPrivAnon)
	if err != nil {
		t.Fatalf("stdlib mmap: %v", err)
	}
	for i := range p {
		p[i] = 0xAA
	}
	addr := unsafe.Pointer(&p[0])
	sysMunmap(addr, uintptr(len(p)))

	// The region must be gone: MAP_FIXED at the same address succeeds and the
	// new page is writable.
	r, _, errno := syscall.Syscall6(syscall.SYS_MMAP, uintptr(addr), uintptr(len(p)), munmapProtRW, munmapPrivAnon|munmapFixed, ^uintptr(0), 0)
	if errno != 0 {
		t.Fatalf("MAP_FIXED remap after sysMunmap: %v", errno)
	}
	if r != uintptr(addr) {
		t.Fatalf("MAP_FIXED remap returned %#x, want %#x", r, uintptr(addr))
	}
	q := unsafe.Slice((*byte)(addr), len(p))
	q[0] = 0x5a
	q[len(q)-1] = 0xa5
	if q[0] != 0x5a || q[len(q)-1] != 0xa5 {
		t.Fatal("remapped page not writable")
	}
	if errno := rawMunmap(addr, uintptr(len(q))); errno != 0 {
		t.Fatalf("raw munmap: %v", errno)
	}
	if err := syscall.Munmap(p); err != nil {
		t.Fatalf("stdlib munmap bookkeeping: %v", err)
	}
}

func BenchmarkSysMunmap(b *testing.B) {
	const pages = 256
	const pageSize = 4096
	region, err := syscall.Mmap(-1, 0, pages*pageSize, munmapProtRW, munmapPrivAnon)
	if err != nil {
		b.Fatalf("stdlib mmap: %v", err)
	}
	defer syscall.Munmap(region)
	base := uintptr(unsafe.Pointer(&region[0]))
	refill := func() {
		for j := 0; j < pages; j++ {
			r, _, errno := syscall.Syscall6(syscall.SYS_MMAP, base+uintptr(j)*pageSize, pageSize, munmapProtRW, munmapPrivAnon|munmapFixed, ^uintptr(0), 0)
			if errno != 0 || r != base+uintptr(j)*pageSize {
				b.Fatalf("refill mmap page %d: r=%#x errno=%v", j, r, errno)
			}
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := i & (pages - 1)
		sysMunmap(unsafe.Pointer(base+uintptr(idx)*pageSize), pageSize)
		if idx == pages-1 {
			b.StopTimer()
			refill()
			b.StartTimer()
		}
	}
	b.StopTimer()
	refill()
}
