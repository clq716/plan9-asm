//go:build amd64 || arm64

// Test of connect(fd, addr, len): negative-path expectations - connecting a
// closed socket to a closed port returns a syscall error, not success.
package syswr

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestConnect(t *testing.T) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Skip("socket unavailable:", err)
	}
	defer syscall.Close(fd)
	sa := &syscall.SockaddrInet4{Port: 1, Addr: [4]byte{127, 0, 0, 1}}
	raw := &syscall.RawSockaddrInet4{Family: syscall.AF_INET}
	raw.Port = 1
	copy(raw.Addr[:], sa.Addr[:])
	rc := connect(int32(fd), unsafe.Pointer(raw), int32(unsafe.Sizeof(*raw)))
	if rc == 0 {
		t.Fatal("connect to 127.0.0.1:1 unexpectedly succeeded")
	}
	if rc != -int32(syscall.ECONNREFUSED) && rc != -int32(syscall.EINVAL) && rc != -int32(syscall.EAGAIN) {
		t.Fatalf("connect rc = %d, want a negative errno", rc)
	}
}

func BenchmarkConnect(b *testing.B) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		b.Skip("socket unavailable:", err)
	}
	defer syscall.Close(fd)
	raw := &syscall.RawSockaddrInet4{Family: syscall.AF_INET, Port: 1}
	cp := unsafe.Pointer(raw)
	ln := int32(unsafe.Sizeof(*raw))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		connect(int32(fd), cp, ln)
	}
}
