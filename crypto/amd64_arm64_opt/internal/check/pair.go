package check

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// Var is a pair of words away from the cache lines of its neighbours, for tests with
// several threads.
type Var struct {
	_ [256]byte
	V [2]uint64
	_ [240]byte
}

// CPUs lists the CPUs this process may use, at most 8.
func CPUs() (cpus []int) {
	var m [16]uint64
	syscall.RawSyscall(syscall.SYS_SCHED_GETAFFINITY, 0, unsafe.Sizeof(m), uintptr(unsafe.Pointer(&m)))
	for i := 0; i < 1024 && len(cpus) < 8; i++ {
		if m[i/64]>>(i%64)&1 != 0 {
			cpus = append(cpus, i)
		}
	}
	return cpus
}

func pin(cpu int) {
	runtime.LockOSThread() // for good: the thread ends with its goroutine
	var m [16]uint64
	m[cpu/64] = 1 << (cpu % 64)
	syscall.RawSyscall(syscall.SYS_SCHED_SETAFFINITY, 0, unsafe.Sizeof(m), uintptr(unsafe.Pointer(&m)))
}

var kept atomic.Uint64 // keeps the results of prep alive

// Pair runs a and b on two threads, rounds times on each pair of CPUs, with i counting up
// from 1, and returns the last i. How often reordering shows depends on the pair. Before
// each round prep puts the variables into the wanted caches, and a varying delay lets the
// two threads meet at different distances. With a single CPU nothing runs and it returns 0.
func Pair(rounds int, prep func(id int) uint64, a, b func(i uint64)) uint64 {
	cpus, last := CPUs(), uint64(0)
	for x := range cpus {
		for _, y := range cpus[x+1:] {
			pair([2]int{cpus[x], y}, last, last+uint64(rounds), prep, a, b)
			last += uint64(rounds)
		}
	}
	return last
}

func pair(cpu [2]int, from, to uint64, prep func(id int) uint64, a, b func(i uint64)) {
	var at [2]struct {
		n atomic.Uint64
		_ [256]byte
	}
	var wg sync.WaitGroup
	for id, f := range []func(uint64){a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pin(cpu[id])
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
			kept.Add(seen)
		}()
	}
	wg.Wait()
}

// Threads runs f on n pinned threads that start together (fewer if the process may use
// fewer CPUs) and returns their number.
func Threads(n int, f func(id int)) int {
	cpus := CPUs()
	n = min(n, len(cpus))
	var ready atomic.Int64
	var wg sync.WaitGroup
	for id := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pin(cpus[id])
			for ready.Add(1); ready.Load() < int64(n); {
			}
			f(id)
		}()
	}
	wg.Wait()
	return n
}
