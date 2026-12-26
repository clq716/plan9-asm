//go:build arm64 || plan9_record

package runtime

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

type portFn = func(*uint64, uint64)

func refAnd64(p *uint64, v uint64) { *p &= v }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(9, 64) {
			for at := 0; at < n; at++ {
				got, v := golden.Place[uint64](at, n), make([]uint64, 1)
				if at%2 == 0 {
					golden.FillEdge(rng, got)
					golden.FillEdge(rng, v)
				} else {
					golden.Fill(rng, got)
					golden.Fill(rng, v)
				}
				want := append([]uint64(nil), got...)
				refAnd64(&want[at], v[0])
				c := rec.Case(im.Name, fmt.Sprint("n", n), got, at, v[0])
				im.Fn(&got[at], v[0])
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

var portX, portY, portWord portVar

var portSeen atomic.Uint64 // keeps the loads of portPrep alive

// portPrep makes the first write of the coming round slow and the load fast.
func portPrep(id int) uint64 { return portX.v + portY.v }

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

// TestPortOrder checks what other threads may see: no update is lost, and the
// operation is a full barrier. In the store buffering test both threads store, call
// the function on a word of their own and load the other variable; at least one of
// them must see the other's store.
func TestPortOrder(t *testing.T) {
	rounds := 1500 // per pair of CPUs
	rec := golden.Open(t, "order")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		c := rec.Case(im.Name, "atomic")
		portWord.v = ^uint64(0)
		lost := [2]int{}
		change := func(id int) func(uint64) {
			bit := uint64(1) << (40 * id)
			return func(uint64) {
				for k := 0; k < 4; k++ {
					im.Fn(&portWord.v, ^bit)
					if atomic.LoadUint64(&portWord.v)&bit != 0 {
						lost[id]++
					}
					atomic.OrUint64(&portWord.v, bit)
				}
			}
		}
		portPair(rounds, portPrep, change(0), change(1))
		if lost != [2]int{} || portWord.v != ^uint64(0) {
			t.Errorf("%s: %v updates were lost, the word ends as %#x", im.Name, lost, portWord.v)
		}
		c.Out(lost[:], portWord.v)

		c = rec.Case(im.Name, "store-load")
		portX.v, portY.v = 0, 0
		var own [2]portVar
		n := rounds * 32 // more than the pairs of 8 CPUs need
		r1, r2 := make([]uint64, n), make([]uint64, n)
		last := portPair(rounds, portPrep,
			func(i uint64) { portX.v = i; im.Fn(&own[0].v, i); r1[i] = portY.v },
			func(i uint64) { portY.v = i; im.Fn(&own[1].v, i); r2[i] = portX.v })
		bad := 0
		for i := uint64(1); i <= last; i++ {
			if r1[i] < i && r2[i] < i {
				bad++
			}
		}
		if bad != 0 {
			t.Errorf("%s: store-load order violated in %d of %d rounds", im.Name, bad, last)
		}
		c.Out(bad, portX.v == last, portY.v == last)
	})
}

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "same-word", 8, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&portWord.v, uint64(i))
		}
	})
	golden.Ref(b, "go", "same-word", 8, func(N int) {
		for i := 0; i < N; i++ {
			atomic.AndUint64(&portWord.v, uint64(i))
		}
	})
	var words [1024]uint64
	golden.Bench(b, impls, "8KB", 8*len(words), func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			for j := range words {
				fn(&words[j], uint64(i))
			}
		}
	})
	golden.Ref(b, "go", "8KB", 8*len(words), func(N int) {
		for i := 0; i < N; i++ {
			for j := range words {
				atomic.AndUint64(&words[j], uint64(i))
			}
		}
	})
}
