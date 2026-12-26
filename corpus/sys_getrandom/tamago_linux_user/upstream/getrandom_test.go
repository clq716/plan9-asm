//go:build amd64 || arm64

// Test of sys_getrandom(buf, n): the syscall must overwrite the buffer
// (explicit expectation: the pre-filled marker pattern is gone).
package linux_user

import (
	"bytes"
	"testing"
)

func TestSysGetrandom(t *testing.T) {
	buf := bytes.Repeat([]byte{0xAA}, 32)
	sys_getrandom(buf, 32)
	if bytes.Equal(buf, bytes.Repeat([]byte{0xAA}, 32)) {
		t.Fatal("buffer unchanged; getrandom did not fill it")
	}
	buf2 := bytes.Repeat([]byte{0xAA}, 32)
	sys_getrandom(buf2, 32)
	if bytes.Equal(buf, buf2) {
		t.Fatal("two calls produced identical buffers")
	}
}

func BenchmarkSysGetrandom(b *testing.B) {
	buf := make([]byte, 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sys_getrandom(buf, 32)
	}
}
