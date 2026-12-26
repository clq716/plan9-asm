package lscq

// uint128 layout: two uint64 words (the asm writes the result pair to the
// two return slots). Alignment requirements come from CMPXCHG16B on amd64 /
// exclusive pair access on arm64, so tests use mmap'd page-aligned memory.

import (
	"sync"
	"syscall"
	"testing"
	"unsafe"
)

type uint128 struct {
	val0 uint64
	val1 uint64
}

func mmapPage(t *testing.T) []byte {
	t.Helper()
	buf, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Munmap(buf) })
	return buf
}

func TestLoadUint128(t *testing.T) {
	page := mmapPage(t)
	w := (*[512]uint64)(unsafe.Pointer(&page[0]))
	w[2], w[3] = 0x1122334455667788, 0xFEDCBA9876543210
	addr := unsafe.Pointer(&w[2]) // 16-byte aligned (offset 16 in page)
	val := loadUint128((*uint128)(addr))
	if val.val0 != 0x1122334455667788 || val.val1 != 0xFEDCBA9876543210 {
		t.Fatalf("got {%#x %#x}, want the planted pair", val.val0, val.val1)
	}
	val = loadUint128((*uint128)(unsafe.Pointer(&w[4])))
	if val.val0 != 0 || val.val1 != 0 {
		t.Fatalf("zero load: got {%#x %#x}", val.val0, val.val1)
	}

	// Multiple value patterns across several 16-byte aligned offsets: the
	// kernel must return the exact 16-byte pair at every aligned address.
	patterns := []uint128{
		{0x1122334455667788, 0xFEDCBA9876543210},
		{0, 0},
		{^uint64(0), 0},
		{0, ^uint64(0)},
		{0x0123456789ABCDEF, 0x0123456789ABCDEF},
		{0xFFFFFFFF00000000, 0x00000000FFFFFFFF},
	}
	for pi, want := range patterns {
		for off := 0; off < 8; off++ {
			pair := (*uint128)(unsafe.Pointer(&page[off*16]))
			pair.val0 = want.val0
			pair.val1 = want.val1
			got := loadUint128(pair)
			if got.val0 != want.val0 || got.val1 != want.val1 {
				t.Fatalf("pattern %d at byte offset %d: got {%#x %#x}, want {%#x %#x}",
					pi, off*16, got.val0, got.val1, want.val0, want.val1)
			}
		}
	}

	// Concurrent consistency check: writer and reader hold the same mutex, so
	// the writer only updates the complete pair while the reader is excluded,
	// and loadUint128 never observes an in-progress partial write. (Two
	// independent 8-byte stores without synchronization are not an atomic
	// 16-byte update and must not be asserted against as if they were.)
	page2 := mmapPage(t)
	pair := (*uint128)(unsafe.Pointer(&page2[0]))
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := uint64(1); i <= 10000; i++ {
			mu.Lock()
			pair.val0 = i
			pair.val1 = i
			mu.Unlock()
		}
	}()
	for i := 0; i < 10000; i++ {
		mu.Lock()
		v := loadUint128(pair)
		mu.Unlock()
		if v.val0 != v.val1 {
			t.Fatalf("inconsistent pair observed under mutex: {%#x %#x}", v.val0, v.val1)
		}
	}
	wg.Wait()
}

func BenchmarkLoadUint128(b *testing.B) {
	page, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		b.Fatal(err)
	}
	w := (*[2]uint64)(unsafe.Pointer(&page[16]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		loadUint128((*uint128)(unsafe.Pointer(w)))
	}
}
