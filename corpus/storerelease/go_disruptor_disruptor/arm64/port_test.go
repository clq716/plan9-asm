//go:build arm64 || plan9_record

package disruptor

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(address *atomic.Int64, value int64)

func refStoreRelease(address *int64, value int64) { atomic.StoreInt64(address, value) }

func portAtomic(p *int64) *atomic.Int64 { return (*atomic.Int64)(unsafe.Pointer(p)) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(9, 64) {
			for at := 0; at < n; at++ {
				got, v := golden.Place[int64](at, n), make([]int64, 1)
				golden.FillEdge(rng, got)
				golden.FillEdge(rng, v)
				want := append([]int64(nil), got...)
				refStoreRelease(&want[at], v[0])
				c := rec.Case(im.Name, fmt.Sprint("n", n), got, at, v[0])
				im.Fn(portAtomic(&got[at]), v[0])
				if d := golden.Diff(got, want); d != "" {
					t.Fatalf("%s n=%d at=%d: %s", im.Name, n, at, d)
				}
				c.Out(got)
			}
		}
	})
}

// portVar keeps a variable away from its neighbours' cache lines.
type portVar struct {
	_ [256]byte
	v uint64
	_ [256]byte
}

var portData, portFlag portVar

var portSeen atomic.Uint64 // keeps the loads of portPrep alive

// portPrep leaves the flag in the cache of the writer (thread 0) and the old
// data in the cache of the reader, so that the flag can overtake the data.
func portPrep(id int) uint64 {
	if id == 0 {
		return atomic.AddUint64(&portFlag.v, 0)
	}
	return portData.v
}

// portCPUs lists the CPUs this process may use, at most 8.
func portCPUs() (cpus []int) {
	var m [16]uint64
	syscall.RawSyscall(syscall.SYS_SCHED_GETAFFINITY, 0, unsafe.Sizeof(m), uintptr(unsafe.Pointer(&m)))
	for i := 0; i < 1024 && len(cpus) < 8; i++ {
		if m[i/64]>>(i%64)&1 != 0 {
			cpus = append(cpus, i)
		}
	}
	return cpus
}

// portPair runs a and b on two threads, rounds times on each pair of CPUs, with i
// counting up from 1, and returns the last i. How often reordering shows depends
// very much on the pair: some never show it, those that share a core always do.
// Before each round prep puts the variables into the wanted caches. The varying
// delay lets the two threads meet at different distances.
func portPair(rounds int, prep func(id int) uint64, a, b func(i uint64)) uint64 {
	cpus, last := portCPUs(), uint64(0)
	for x := range cpus {
		for _, y := range cpus[x+1:] {
			portPairOn([2]int{cpus[x], y}, last, last+uint64(rounds), prep, a, b)
			last += uint64(rounds)
		}
	}
	return last
}

func portPairOn(cpu [2]int, from, to uint64, prep func(id int) uint64, a, b func(i uint64)) {
	var at [2]struct {
		n atomic.Uint64
		_ [256]byte
	}
	var wg sync.WaitGroup
	for id, f := range []func(uint64){a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread() // for good: the thread ends with this goroutine
			var m [16]uint64
			m[cpu[id]/64] = 1 << (cpu[id] % 64)
			syscall.RawSyscall(syscall.SYS_SCHED_SETAFFINITY, 0, unsafe.Sizeof(m), uintptr(unsafe.Pointer(&m)))
			meet := func(n uint64) {
				at[id].n.Store(n)
				for spin := 1; at[1-id].n.Load() < n; spin++ {
					if spin%4000 == 0 {
						syscall.RawSyscall(syscall.SYS_SCHED_YIELD, 0, 0, 0)
					}
				}
			}
			seen := uint64(0)
			for i := from + 1; i <= to; i++ {
				meet(2*i - 1)
				seen += prep(id)
				meet(2 * i)
				delay := i / 2 % 128
				if i&1 == uint64(id) {
					delay = 0
				}
				for ; delay > 0; delay-- {
				}
				f(i)
			}
			portSeen.Add(seen)
		}()
	}
	wg.Wait()
}

// TestPortOrder checks what other threads may see: the store publishes the plain
// store before it, and a reader never sees half of a value.
func TestPortOrder(t *testing.T) {
	rounds := 1500 // per pair of CPUs
	rec := golden.Open(t, "order")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portData.v, portFlag.v = 0, 0
		flag := (*int64)(unsafe.Pointer(&portFlag.v))
		late, torn := 0, 0
		c := rec.Case(im.Name, "publish")
		last := portPair(rounds, portPrep,
			func(i uint64) { portData.v = i; im.Fn(portAtomic(flag), int64(i<<32|i)) },
			func(i uint64) {
				f := atomic.LoadUint64(&portFlag.v)
				d := portData.v
				if f>>32 != f&0xffffffff {
					torn++
				}
				if d < f>>32 {
					late++
				}
			})
		if late != 0 || torn != 0 {
			t.Errorf("%s: of %d rounds, data older than the flag in %d, torn value in %d", im.Name, last, late, torn)
		}
		c.Out(late, torn, portData.v == last, portFlag.v == last<<32|last)
	})
}

func BenchmarkPort(b *testing.B) {
	flag := (*int64)(unsafe.Pointer(&portFlag.v))
	golden.Bench(b, impls, "store", 8, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(portAtomic(flag), int64(i))
		}
	})
	golden.Ref(b, "go", "store", 8, func(N int) {
		for i := 0; i < N; i++ {
			atomic.StoreInt64(flag, int64(i))
		}
	})
}
