//go:build linux && amd64

package target

import (
	"syscall"
	"testing"
	"unsafe"
)

const (
	mmapProtRW   = syscall.PROT_READ | syscall.PROT_WRITE
	mmapPrivAnon = syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS
	mmapFixed    = syscall.MAP_FIXED
)

func rawMunmap(addr unsafe.Pointer, n uintptr) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_MUNMAP, uintptr(addr), n, 0)
	return errno
}

func TestSysMmap(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	p, err := sysMmap(nil, 4096, mmapProtRW, mmapPrivAnon, -1, 0)
	if err != 0 {
		t.Fatalf("sysMmap err = %d, want 0", err)
	}
	if p == nil {
		t.Fatal("sysMmap returned nil pointer")
	}
	buf := unsafe.Slice((*byte)(p), 4096)
	for i := range buf {
		buf[i] = byte(i)
	}
	for i := range buf {
		if buf[i] != byte(i) {
			t.Fatalf("byte %d = %d, want %d", i, buf[i], byte(i))
		}
	}

	// Zero length must fail with EINVAL (22).
	if _, err := sysMmap(nil, 0, mmapProtRW, mmapPrivAnon, -1, 0); err != 22 {
		t.Fatalf("sysMmap(n=0) err = %d, want 22", err)
	}

	// A non-anonymous mapping with fd=-1 must fail with EBADF (9).
	if _, err := sysMmap(nil, 4096, mmapProtRW, syscall.MAP_PRIVATE, -1, 0); err != int(syscall.EBADF) {
		t.Fatalf("sysMmap(fd=-1) err = %d, want %d", err, int(syscall.EBADF))
	}

	// Unmap via the stdlib syscall and prove the region is gone by re-mapping
	// the same address with MAP_FIXED.
	if errno := rawMunmap(unsafe.Pointer(&buf[0]), uintptr(len(buf))); errno != 0 {
		t.Fatalf("raw munmap: %v", errno)
	}
	p2, err := sysMmap(p, 4096, mmapProtRW, mmapPrivAnon|mmapFixed, -1, 0)
	if err != 0 {
		t.Fatalf("fixed re-mmap err = %d, want 0", err)
	}
	if p2 != p {
		t.Fatalf("fixed re-mmap address %v != %v", p2, p)
	}
	buf2 := unsafe.Slice((*byte)(p2), 4096)
	buf2[0] = 0x5a
	if buf2[0] != 0x5a {
		t.Fatal("remapped page not writable")
	}
	if errno := rawMunmap(unsafe.Pointer(&buf2[0]), uintptr(len(buf2))); errno != 0 {
		t.Fatalf("raw munmap 2: %v", errno)
	}
}

func BenchmarkSysMmap(b *testing.B) {
	const batch = 256
	var pool [batch]unsafe.Pointer
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p, err := sysMmap(nil, 4096, mmapProtRW, mmapPrivAnon, -1, 0)
		if err != 0 || p == nil {
			b.Fatalf("sysMmap = (%v, %d), want valid page", p, err)
		}
		pool[i&(batch-1)] = p
		if i&(batch-1) == batch-1 {
			b.StopTimer()
			for j := range pool {
				if pool[j] != nil {
					if errno := rawMunmap(pool[j], 4096); errno != 0 {
						b.Fatalf("raw munmap: %v", errno)
					}
					pool[j] = nil
				}
			}
			b.StartTimer()
		}
	}
	b.StopTimer()
	for j := range pool {
		if pool[j] != nil {
			if errno := rawMunmap(pool[j], 4096); errno != 0 {
				b.Fatalf("raw munmap: %v", errno)
			}
		}
	}
}
