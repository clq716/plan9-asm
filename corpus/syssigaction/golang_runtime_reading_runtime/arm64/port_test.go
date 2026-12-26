//go:build linux && (arm64 || plan9_record)

package runtime

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(sig uintptr, new, old *sigactiont, size uintptr) int32

const (
	portNoCldStop = 1
	portNoCldWait = 2
	portOnStack   = 0x08000000
	portRestart   = 0x10000000
	portNoDefer   = 0x40000000
	portNoMask    = 1<<(9-1) | 1<<(19-1) // the kernel never blocks SIGKILL and SIGSTOP
)

func refSigaction(sig uintptr, new, old *sigactiont, size uintptr) int32 {
	_, _, e := syscall.RawSyscall6(syscall.SYS_RT_SIGACTION, sig, uintptr(unsafe.Pointer(new)), uintptr(unsafe.Pointer(old)), size, 0, 0)
	return -int32(e)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)

		// Errors: the result is negative and nothing changes.
		bad := (*sigactiont)(unsafe.Add(unsafe.Pointer(nil), 8)) // an address that is not mapped
		for _, x := range []struct {
			what   string
			sig    uintptr
			nw, od *sigactiont
			size   uintptr
			want   syscall.Errno
		}{
			{what: "size 0", sig: 12, size: 0, want: syscall.EINVAL},
			{what: "size 4", sig: 12, size: 4, want: syscall.EINVAL},
			{what: "size 16", sig: 12, size: 16, want: syscall.EINVAL},
			{what: "size 2^32+8", sig: 12, size: 1<<32 + 8, want: syscall.EINVAL},
			{what: "signal 0", sig: 0, size: 8, want: syscall.EINVAL},
			{what: "signal 65", sig: 65, size: 8, want: syscall.EINVAL},
			{what: "signal -1", sig: ^uintptr(0), size: 8, want: syscall.EINVAL},
			{what: "set SIGKILL", sig: 9, nw: &sigactiont{}, size: 8, want: syscall.EINVAL},
			{what: "set SIGSTOP", sig: 19, nw: &sigactiont{}, size: 8, want: syscall.EINVAL},
			{what: "new not mapped", sig: 12, nw: bad, size: 8, want: syscall.EFAULT},
			{what: "old not mapped", sig: 12, od: bad, size: 8, want: syscall.EFAULT},
		} {
			c := rec.Case(im.Name, x.what, x.sig, x.size)
			got := im.Fn(x.sig, x.nw, x.od, x.size)
			if ref := refSigaction(x.sig, x.nw, x.od, x.size); got != -int32(x.want) || got != ref {
				t.Fatalf("%s %s: %d, want %d, syscall package %d", im.Name, x.what, got, -int32(x.want), ref)
			}
			c.Out(got)
		}

		// Set, read and replace the action of signals that nobody sends. The first
		// call reads and sets at once. A new action must not be delivered, so its
		// handler is SIG_DFL or SIG_IGN.
		for i := 0; i < 60; i++ {
			sig := uintptr([]int{12, 40, 64}[i%3]) // SIGUSR2 and two real-time signals
			var before, saved sigactiont
			if e := refSigaction(sig, nil, &before, 8); e != 0 {
				t.Fatal(e)
			}
			first := sigactiont{handler: uintptr(i & 1), mask: rng.Uint64()}
			for _, f := range []uint64{portNoCldStop, portNoCldWait, portOnStack, portRestart, portNoDefer} {
				if rng.Uint64()&1 != 0 {
					first.flags |= f
				}
			}
			second := sigactiont{handler: uintptr(i >> 1 & 1), mask: ^first.mask}
			c := rec.Case(im.Name, "set and get", sig, first, second)
			e1 := im.Fn(sig, &first, &saved, 8)
			var got, got2, ref2 sigactiont
			e2 := im.Fn(sig, &second, &got, 8)
			e3 := im.Fn(sig, nil, &got2, 8)
			refSigaction(sig, nil, &ref2, 8)
			e4 := im.Fn(sig, &before, nil, 8)
			var after sigactiont
			refSigaction(sig, nil, &after, 8)
			first.mask &^= portNoMask
			second.mask &^= portNoMask
			if e1|e2|e3|e4 != 0 || saved != before || got != first || got2 != second || ref2 != second || after != before {
				t.Fatalf("%s signal %d: results %d %d %d %d\nbefore %x, saved %x, after %x\nset %x, got %x\nset %x, got %x %x",
					im.Name, sig, e1, e2, e3, e4, before, saved, after, first, got, second, got2, ref2)
			}
			c.Out(e1, e2, e3, e4, got, got2)
		}

		// Reading SIGKILL is allowed. The Go runtime's handler, saved, replaced by
		// SIG_IGN and put back, receives the signal again.
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGUSR2)
		defer signal.Stop(ch)
		var goAction, kill sigactiont
		c := rec.Case(im.Name, "deliver")
		e0 := im.Fn(9, nil, &kill, 8)
		e1 := im.Fn(12, &sigactiont{handler: 1}, &goAction, 8)
		syscall.Kill(os.Getpid(), syscall.SIGUSR2) // ignored
		e2 := im.Fn(12, &goAction, nil, 8)
		time.Sleep(time.Millisecond)
		early := len(ch)
		syscall.Kill(os.Getpid(), syscall.SIGUSR2)
		select {
		case <-ch:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: the restored handler was not called", im.Name)
		}
		if e0|e1|e2 != 0 || early != 0 || goAction.handler < 2 || kill != (sigactiont{}) {
			t.Fatalf("%s: results %d %d %d, %d signals while ignored, SIGKILL %x", im.Name, e0, e1, e2, early, kill)
		}
		c.Out(e0, e1, e2, early, kill)
	})
}

func BenchmarkPort(b *testing.B) {
	var old sigactiont
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(12, nil, &old, 8)
		}
	}
	golden.Bench(b, impls, "query", 0, run)
	golden.Ref(b, "go", "query", 0, func(N int) { run(refSigaction, N) })
}
