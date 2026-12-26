package target

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const (
	futexWait = 0
	futexWake = 1
)

func TestFutex(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	var word uint32
	addr := unsafe.Pointer(&word)

	// FUTEX_WAKE with no waiters returns 0.
	word = 0
	if got := futex(addr, futexWake, 1, nil, nil, 0); got != 0 {
		t.Fatalf("FUTEX_WAKE no waiters = %d, want 0", got)
	}

	// FUTEX_WAIT with a mismatched value returns -EAGAIN (-11).
	word = 5
	if got := futex(addr, futexWait, 4, nil, nil, 0); got != -int32(syscall.EAGAIN) {
		t.Fatalf("FUTEX_WAIT mismatch = %d, want %d", got, -int32(syscall.EAGAIN))
	}

	// Real wait/wake across two OS threads.
	word = 0
	tidCh := make(chan int, 1)
	resCh := make(chan int32, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		tidCh <- syscall.Gettid()
		resCh <- futex(addr, futexWait, 0, nil, nil, 0)
	}()
	tid := <-tidCh
	waitThreadBlocked(t, tid)
	atomic.StoreUint32(&word, 1)
	if got := futex(addr, futexWake, 1, nil, nil, 0); got != 1 {
		t.Fatalf("FUTEX_WAKE = %d, want 1", got)
	}
	select {
	case r := <-resCh:
		if r != 0 {
			t.Fatalf("FUTEX_WAIT result = %d, want 0", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("FUTEX_WAIT did not return after wake")
	}
}

func waitThreadBlocked(t *testing.T, tid int) {
	t.Helper()
	path := fmt.Sprintf("/proc/self/task/%d/status", tid)
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "State:") {
				f := strings.Fields(line)
				if len(f) >= 2 && (f[1] == "S" || f[1] == "D") {
					return
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("thread %d did not block in futex; status:\n%s", tid, data)
		}
		time.Sleep(500 * time.Microsecond)
	}
}

func BenchmarkFutex(b *testing.B) {
	var word uint32
	addr := unsafe.Pointer(&word)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := futex(addr, futexWake, 1, nil, nil, 0); got != 0 {
			b.Fatalf("FUTEX_WAKE = %d, want 0", got)
		}
	}
}
