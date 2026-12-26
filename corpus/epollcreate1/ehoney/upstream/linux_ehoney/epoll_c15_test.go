package runtime

import "syscall"

import "testing"

func TestEpollcreate1(t *testing.T) {
	fd := epollcreate1(0)
	if fd < 0 {
		t.Fatalf("epollcreate1(0) = %d, want a valid fd", fd)
	}
	syscall.Close(int(fd))
	// EPOLL_CLOEXEC (0x80000) must also produce a valid fd.
	fd = epollcreate1(0x80000)
	if fd < 0 {
		t.Fatalf("epollcreate1(EPOLL_CLOEXEC) = %d, want a valid fd", fd)
	}
	syscall.Close(int(fd))
}

func BenchmarkEpollcreate1(b *testing.B) {
	for i := 0; i < b.N; i++ {
		fd := epollcreate1(0)
		if fd >= 0 {
			syscall.Close(int(fd))
		}
	}
}
