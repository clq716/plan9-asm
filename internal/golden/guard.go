package golden

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

const (
	pageUnit = 65536 // covers 4K and 64K kernels
	canary   = 0xC3
	dirty    = 0xDB
	canaries = 256
)

type region struct {
	mem    []byte // accessible part, inaccessible pages on both sides
	lo, hi int    // canary bytes
}

type ring struct {
	regions []*region
	next    int
}

var (
	rings  = map[int]*ring{}
	broken []string
	slack  int
)

// SlackAMD64 leaves readable bytes around each buffer on amd64 only. Use it when
// the original assembly reads (never writes) beyond its slices.
func SlackAMD64(bytes int) {
	if runtime.GOARCH == "amd64" {
		slack = bytes
	}
}

func get(size int) *region {
	class := pageUnit
	for class < size+2*canaries+2*slack {
		class *= 2
	}
	r := rings[class]
	if r == nil {
		r = &ring{}
		rings[class] = r
	}
	limit := 64
	if class > 4*pageUnit {
		limit = 16
	}
	if len(r.regions) < limit {
		m, err := syscall.Mmap(-1, 0, class+2*pageUnit, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
		if err != nil {
			panic(err)
		}
		if err := syscall.Mprotect(m[:pageUnit], syscall.PROT_NONE); err != nil {
			panic(err)
		}
		if err := syscall.Mprotect(m[pageUnit+class:], syscall.PROT_NONE); err != nil {
			panic(err)
		}
		r.regions = append(r.regions, &region{mem: m[pageUnit : pageUnit+class : pageUnit+class]})
		return r.regions[len(r.regions)-1]
	}
	g := r.regions[r.next]
	r.next = (r.next + 1) % limit
	g.verify()
	return g
}

func (g *region) verify() {
	for i := g.lo; i < g.hi; i++ {
		if g.mem[i] != canary {
			broken = append(broken, "memory next to a buffer was overwritten")
			break
		}
	}
	g.lo, g.hi = 0, 0
}

func checkCanaries(t testing.TB) {
	for _, r := range rings {
		for _, g := range r.regions {
			g.verify()
		}
	}
	for i, s := range broken {
		if i < 3 {
			t.Errorf("%s", s)
		}
	}
	broken = nil
}

func (g *region) use(from, n, lo, hi int) unsafe.Pointer {
	g.lo, g.hi = lo, hi
	for i := lo; i < hi; i++ {
		g.mem[i] = canary
	}
	b := g.mem[from : from+n]
	for i := range b {
		b[i] = dirty
	}
	if n == 0 && from == len(g.mem) {
		from-- // keep the pointer inside the mapping
	}
	return unsafe.Pointer(&g.mem[from])
}

// Buf returns n elements that end exactly at an inaccessible page. The memory is
// filled with a pattern, so an output that is never written is noticed. It stays
// valid until about 60 further buffers (16 above 256 KB) have been requested.
func Buf[T any](n int) []T {
	var z T
	size := n * int(unsafe.Sizeof(z))
	g := get(size)
	from := len(g.mem) - slack - size
	return unsafe.Slice((*T)(g.use(from, size, from-canaries, from)), n)[:n:n]
}

// Head returns n elements that start right after an inaccessible page.
func Head[T any](n int) []T {
	var z T
	size := n * int(unsafe.Sizeof(z))
	g := get(size)
	return unsafe.Slice((*T)(g.use(slack, size, slack+size, slack+size+canaries)), n)[:n:n]
}

// Place alternates between Buf (even i) and Head (odd i).
func Place[T any](i, n int) []T {
	if i&1 == 0 {
		return Buf[T](n)
	}
	return Head[T](n)
}

// Off returns n bytes at the given byte offset from an alignment of 64, with
// guard bytes on both sides. Use it to vary alignment.
func Off[T any](offset, n int) []T {
	var z T
	size := n * int(unsafe.Sizeof(z))
	g := get(size + canaries + offset)
	from := canaries + offset
	return unsafe.Slice((*T)(g.use(from, size, from+size, from+size+canaries)), n)[:n:n]
}

// New returns a pointer to one dirty T that ends at an inaccessible page (even
// i) or starts after one (odd i), aligned for T.
func New[T any](i int) *T { return &Place[T](i, 1)[0] }
