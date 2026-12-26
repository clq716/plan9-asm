package runtime

import (
	"testing"
	"unsafe"
)

// rlimit mirrors the kernel struct rlimit (two 64-bit fields).
type rlimit struct {
	rlimCur uint64
	rlimMax uint64
}

func TestGetrlimit(t *testing.T) {
	// RLIMIT_NOFILE (7): must succeed and report a positive soft limit.
	var rl rlimit
	if ret := getrlimit(7, unsafe.Pointer(&rl)); ret != 0 {
		t.Fatalf("getrlimit(NOFILE) = %d, want 0", ret)
	}
	if rl.rlimCur == 0 || rl.rlimMax == 0 {
		t.Fatalf("getrlimit(NOFILE) limits = %+v, want positive values", rl)
	}
	if rl.rlimMax < rl.rlimCur {
		t.Fatalf("rlimMax %d < rlimCur %d", rl.rlimMax, rl.rlimCur)
	}
	// Invalid kind must fail with the negative errno convention.
	if ret := getrlimit(99, unsafe.Pointer(&rl)); ret >= 0 {
		t.Fatalf("getrlimit(99) = %d, want negative errno", ret)
	}
}

func BenchmarkGetrlimit(b *testing.B) {
	var rl rlimit
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = getrlimit(7, unsafe.Pointer(&rl))
	}
}