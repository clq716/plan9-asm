package runtime

import (
	"syscall"
	"testing"
)

// epollevent mirrors the kernel epoll_event (16 bytes on 64-bit).
type epollevent struct {
	events uint32
	pad    [4]byte
	data   uint64
}

func TestEpollwait(t *testing.T) {
	efd := epollcreate1(0)
	if efd < 0 {
		t.Fatalf("epollcreate1 failed: %d", efd)
	}
	defer syscall.Close(int(efd))

	r, w, err := syscall.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(r)
	defer syscall.Close(w)

	// Register the read end for EPOLLIN via stdlib epoll_ctl.
	evt := syscall.EpollEvent{Events: 0x1}
	if err := syscall.EpollCtl(int(efd), 1 /* ADD */, r, &evt); err != nil {
		t.Fatal(err)
	}

	// Empty epoll wait with timeout 0 returns 0.
	efd2 := epollcreate1(0)
	if efd2 < 0 {
		t.Fatalf("epollcreate1 failed: %d", efd2)
	}
	defer syscall.Close(int(efd2))
	var idle [1]epollevent
	if n := epollwait(efd2, &idle[0], 1, 0); n != 0 {
		t.Fatalf("epollwait(empty) = %d, want 0", n)
	}

	// Signal the pipe and wait.
	if _, err := syscall.Write(w, []byte("x")); err != nil {
		t.Fatal(err)
	}
	var events [1]epollevent
	n := epollwait(efd, &events[0], 1, 0)
	if n != 1 {
		t.Fatalf("epollwait = %d, want 1", n)
	}
	if events[0].events&0x1 == 0 {
		t.Fatalf("events = %#x, want EPOLLIN set", events[0].events)
	}
}

func BenchmarkEpollwait(b *testing.B) {
	efd := epollcreate1(0)
	var idle [1]epollevent
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = epollwait(efd, &idle[0], 1, 0)
	}
	syscall.Close(int(efd))
}
