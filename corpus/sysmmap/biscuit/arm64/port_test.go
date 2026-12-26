//go:build linux && (arm64 || plan9_record)

package target

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (unsafe.Pointer, int)

const (
	portPage = 65536 // a multiple of every page size in use
	portRW   = syscall.PROT_READ | syscall.PROT_WRITE
	portAnon = syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS
	portKeep = 0x100000 // MAP_FIXED_NOREPLACE
)

func refMmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (unsafe.Pointer, int) {
	p, _, e := syscall.RawSyscall6(syscall.SYS_MMAP, uintptr(addr), n, uintptr(prot), uintptr(flags), uintptr(fd), uintptr(off))
	if e != 0 {
		return nil, int(e)
	}
	return unsafe.Add(unsafe.Pointer(nil), p), 0
}

func portUnmap(t testing.TB, p unsafe.Pointer, n uintptr) {
	if _, _, e := syscall.RawSyscall(syscall.SYS_MUNMAP, uintptr(p), n, 0); e != 0 {
		t.Fatalf("munmap: %v", e)
	}
}

// portMapping returns permissions and file offset of the mapping that holds p.
func portMapping(t testing.TB, p unsafe.Pointer) string {
	text, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(text), "\n") {
		var lo, hi, off uintptr
		var perm string
		if k, _ := fmt.Sscanf(l, "%x-%x %s %x", &lo, &hi, &perm, &off); k == 4 && lo <= uintptr(p) && uintptr(p) < hi {
			return fmt.Sprintf("%s %#x", perm, off+uintptr(p)-lo)
		}
	}
	return "not mapped"
}

func TestPort(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	wo, err := os.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer wo.Close()
	os.Remove(name) // so that a crash leaves nothing behind
	offsets := []uint32{0, portPage, 5 * portPage, 0x7fff0000, 0x80000000, 0x80010000, 0xffff0000}
	for _, off := range offsets { // a sparse file, only these pages take space
		if _, err := f.WriteAt([]byte(fmt.Sprintf("page at %#010x", off)), int64(off)); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Truncate(1<<32 + portPage); err != nil {
		t.Fatal(err)
	}
	fd := int32(f.Fd())

	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		// Failures: errno is positive and the pointer nil.
		area, e := refMmap(nil, 4*portPage, portRW, portAnon, -1, 0)
		if e != 0 {
			t.Fatal(e)
		}
		for _, x := range []struct {
			what            string
			addr            unsafe.Pointer
			n               uintptr
			prot, flags, fd int32
			off             uint32
			want            syscall.Errno
		}{
			{"zero length", nil, 0, portRW, portAnon, -1, 0, syscall.EINVAL},
			{"neither shared nor private", nil, portPage, portRW, syscall.MAP_ANONYMOUS, -1, 0, syscall.EINVAL},
			{"unaligned offset", nil, portPage, portRW, syscall.MAP_PRIVATE, fd, 1, syscall.EINVAL},
			{"unaligned fixed address", unsafe.Add(area, 1), portPage, portRW, portAnon | syscall.MAP_FIXED, -1, 0, syscall.EINVAL},
			{"bad descriptor", nil, portPage, portRW, syscall.MAP_PRIVATE, -1, 0, syscall.EBADF},
			{"write-only descriptor", nil, portPage, syscall.PROT_READ, syscall.MAP_PRIVATE, int32(wo.Fd()), 0, syscall.EACCES},
			{"length 2^62", nil, 1 << 62, portRW, portAnon, -1, 0, syscall.ENOMEM},
			{"length 2^64-1", nil, ^uintptr(0), portRW, portAnon, -1, 0, syscall.ENOMEM},
			{"address 2^60", unsafe.Add(unsafe.Pointer(nil), 1<<60), portPage, portRW, portAnon | syscall.MAP_FIXED, -1, 0, syscall.ENOMEM},
			{"occupied address", area, portPage, portRW, portAnon | portKeep, -1, 0, syscall.EEXIST},
		} {
			c := rec.Case(im.Name, x.what, x.n, x.prot, x.flags, x.off)
			p, e := im.Fn(x.addr, x.n, x.prot, x.flags, x.fd, x.off)
			if p != nil || e != int(x.want) {
				t.Fatalf("%s %s: got (%v, %d) want (nil, %d)", im.Name, x.what, p, e, int(x.want))
			}
			if rp, re := refMmap(x.addr, x.n, x.prot, x.flags, x.fd, x.off); rp != p || re != e {
				t.Fatalf("%s %s: got (%v, %d), syscall package (%v, %d)", im.Name, x.what, p, e, rp, re)
			}
			c.Out(p == nil, e)
		}

		// Anonymous memory: every protection, zeroed, at a chosen address too.
		for prot, perm := range []string{"---p", "r--p", "-w-p", "rw-p"} {
			for _, at := range []unsafe.Pointer{nil, area, unsafe.Add(area, 2*portPage)} {
				flags := int32(portAnon)
				if at != nil {
					flags |= syscall.MAP_FIXED
					unsafe.Slice((*byte)(at), portPage)[5] = 1 // must be gone afterwards
				}
				c := rec.Case(im.Name, "anonymous", prot, flags)
				p, e := im.Fn(at, portPage, int32(prot), flags, -1, 0)
				if p == nil || e != 0 || at != nil && p != at {
					t.Fatalf("%s prot %d at %v: got (%v, %d)", im.Name, prot, at, p, e)
				}
				got := portMapping(t, p)[:4]
				if got != perm {
					t.Fatalf("%s prot %d: mapped as %s, want %s", im.Name, prot, got, perm)
				}
				if prot == portRW {
					b := unsafe.Slice((*byte)(p), portPage)
					for i := range b {
						if b[i] != 0 {
							t.Fatalf("%s: byte %d is %d", im.Name, i, b[i])
						}
						b[i] = byte(i)
					}
				}
				c.Out(e, got)
				if at == nil {
					portUnmap(t, p, portPage)
				} else if q, e := refMmap(at, portPage, portRW, portAnon|syscall.MAP_FIXED, -1, 0); q != at || e != 0 {
					t.Fatal(q, e)
				}
			}
		}

		// Files: the offset is unsigned.
		for _, off := range offsets {
			c := rec.Case(im.Name, "file", off)
			p, e := im.Fn(nil, portPage, syscall.PROT_READ, syscall.MAP_SHARED, fd, off)
			if p == nil || e != 0 {
				t.Fatalf("%s offset %#x: got (%v, %d)", im.Name, off, p, e)
			}
			where, want := portMapping(t, p), fmt.Sprintf("r--s %#x", off)
			if where != want {
				t.Fatalf("%s: mapped as %s, want %s", im.Name, where, want)
			}
			text := string(unsafe.Slice((*byte)(p), 20))
			if want := fmt.Sprintf("page at %#010x", off); text != want {
				t.Fatalf("%s offset %#x: read %q, want %q", im.Name, off, text, want)
			}
			c.Out(e, where, text)
			portUnmap(t, p, portPage)
		}

		// With hackmode the jump target returns to the caller and nothing is
		// mapped, so the old contents of the page survive.
		b := unsafe.Slice((*byte)(area), portPage)
		for _, mode := range []uintptr{1, 1 << 40, 1 << 63, 0} {
			b[7] = 77
			c := rec.Case(im.Name, "hackmode", mode)
			hackmode = mode
			im.Fn(area, portPage, portRW, portAnon|syscall.MAP_FIXED, -1, 0)
			hackmode = 0
			if mapped := b[7] == 0; mapped != (mode == 0) {
				t.Fatalf("%s: hackmode %#x: mapped = %v", im.Name, mode, mapped)
			}
			c.Out(b[7])
		}
		portUnmap(t, area, 4*portPage)
	})
}

func BenchmarkPort(b *testing.B) {
	run := func(fn portFn, N int, n uintptr) {
		for i := 0; i < N; i++ {
			if p, _ := fn(nil, n, portRW, portAnon, -1, 0); p != nil {
				portUnmap(b, p, n)
			}
		}
	}
	for _, x := range []struct {
		label string
		n     uintptr
	}{{"error", 0}, {"map+unmap", portPage}} {
		golden.Bench(b, impls, x.label, 0, func(fn portFn, N int) { run(fn, N, x.n) })
		golden.Ref(b, "go", x.label, 0, func(N int) { run(refMmap, N, x.n) })
	}
}
