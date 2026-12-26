package pc

import (
	"runtime"
	"testing"
)

// GetCallerSkip1 dereferences the frame pointer twice, so from skip1Caller it
// returns a program counter in the caller of skip1Middle, which is the test.

//go:noinline
func skip1Caller() uintptr {
	var pad [64]byte
	_ = pad
	return GetCallerSkip1()
}

//go:noinline
func skip1Middle() uintptr {
	var pad [64]byte
	_ = pad
	return skip1Caller()
}

//go:noinline
func skip1Outer() uintptr {
	var pad [64]byte
	_ = pad
	return skip1Middle()
}

func TestGetCallerSkip1(t *testing.T) {
	pc := skip1Middle()
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		t.Fatalf("GetCallerSkip1() = %#x, which is not a code address", pc)
	}
	if got, want := fn.Name(), "plan9.local/amd64_arm64/GetCallerSkip1.TestGetCallerSkip1"; got != want {
		t.Fatalf("GetCallerSkip1() = %#x in %q, want a program counter inside %q", pc, got, want)
	}
}

// One frame deeper the result must follow the chain: from skip1Caller through
// skip1Middle it now points into skip1Outer.
func TestGetCallerSkip1FollowsDepth(t *testing.T) {
	pc := skip1Outer()
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		t.Fatalf("GetCallerSkip1() = %#x, which is not a code address", pc)
	}
	if got, want := fn.Name(), "plan9.local/amd64_arm64/GetCallerSkip1.skip1Outer"; got != want {
		t.Fatalf("GetCallerSkip1() = %#x in %q, want a program counter inside %q", pc, got, want)
	}
}

func BenchmarkGetCallerSkip1(b *testing.B) {
	var pc uintptr
	for i := 0; i < b.N; i++ {
		pc = skip1Caller()
	}
	if pc == 0 {
		b.Fatal("GetCallerSkip1() = 0")
	}
}
