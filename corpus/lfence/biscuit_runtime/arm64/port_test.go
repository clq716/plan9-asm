//go:build arm64 || plan9_record

package runtime

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func()

// portVar keeps a variable away from its neighbours' cache lines.
type portVar struct {
	_ [256]byte
	v uint64
	_ [256]byte
}

var portData, portFlag portVar

var portSeen atomic.Uint64 // keeps the loads of portPrep alive

var portLoaded uint64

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

// TestPort is a message-passing test: the writer publishes with an ordered store,
// the reader uses plain loads with only the fence between them.
func TestPort(t *testing.T) {
	rounds := 1500 // per pair of CPUs
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		fence := im.Fn
		portData.v, portFlag.v = 0, 0
		c := rec.Case(im.Name, "load-load")
		late := 0
		last := portPair(rounds, portPrep,
			func(i uint64) { portData.v = i; atomic.StoreUint64(&portFlag.v, i) },
			func(i uint64) {
				f := portFlag.v
				fence()
				if portData.v < f {
					late++
				}
			})
		if late != 0 {
			t.Errorf("%s: data older than the flag in %d of %d rounds", im.Name, late, last)
		}
		c.Out(late, portData.v == last, portFlag.v == last)
	})
}

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "idle", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn()
		}
	})
	golden.Bench(b, impls, "after-load", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portLoaded += portData.v
			fn()
		}
	})
}
