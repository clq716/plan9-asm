package runtime

import "syscall"

import "testing"

func TestEpollcreate(t *testing.T) {
	fd := epollcreate(16)
	if fd < 0 {
		t.Fatalf("epollcreate(16) = %d, want a valid fd", fd)
	}
	syscall.Close(int(fd))
}

func BenchmarkEpollcreate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		fd := epollcreate(16)
		if fd >= 0 {
			syscall.Close(int(fd))
		}
	}
}
