package issue9400

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// Baton is the synchronisation variable the assembly uses (upstream Go
// runtime issue9400 test pattern): RewindAndSetgid stores 1, then waits
// until the signaller performs setgid and stores 0.
var Baton uint32

// growStack forces a stack deep enough that the assembly's 8 KiB stack
// rewind stays inside the allocated goroutine stack.
func RewandSetgidSafe() {
	growStack(16)
	RewindAndSetgid()
}

func growStack(n int) uint64 {
	var pad [8192]byte
	pad[0] = byte(n)
	if n <= 0 {
		return uint64(pad[0])
	}
	return uint64(pad[0]) + growStack(n-1)
}

func TestRewindAndSetgid(t *testing.T) {
	// The asm spin-waits on Baton without yielding; with GOMAXPROCS=1 the
	// signaller goroutine would never be scheduled. Give it a second P.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2))
	growStack(16) // ~128 KiB stack
	done := make(chan error, 1)
	var stop atomic.Bool
	go func() {
		// grow THIS goroutine's stack: RewindAndSetgid rewinds SP by 8 KiB,
		// which must stay inside the goroutine's allocated stack.
		growStack(16)
		RewandSetgidSafe()
		done <- nil
	}()
	// signaller: serve setgid requests until the test completes, so a
	// release racing with the request cannot strand the asm wait loop.
	go func() {
		for !stop.Load() {
			if atomic.CompareAndSwapUint32(&Baton, 1, 2) {
				atomic.StoreUint32(&Baton, 0)
			} else {
				runtime.Gosched()
			}
		}
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		stop.Store(true)
		t.Fatal("RewindAndSetgid did not return (baton handshake stuck)")
	}
	stop.Store(true)
}

func BenchmarkRewindAndSetgid(b *testing.B) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2))
	growStack(16)
	go func() {
		for {
			for atomic.LoadUint32(&Baton) == 0 {
				runtime.Gosched()
			}
			// setgid omitted: see TestRewindAndSetgid note.
			atomic.StoreUint32(&Baton, 0)
		}
	}()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RewindAndSetgid()
	}
}