package fpinfo

import (
	"runtime"
	"testing"
	"unsafe"
)

// growStack forces the goroutine stack to its final size before the frame
// pointer addresses are compared, so no stack copy moves them in between.
//
//go:noinline
func growStack(depth int) int {
	var pad [256]byte
	_ = pad
	if depth == 0 {
		return 0
	}
	return growStack(depth-1) + int(pad[0])
}

// getFP returns the frame pointer of its caller: the slot that holds the
// caller's saved frame pointer, with the return address one word above it.

//go:noinline
func fpCaller() *uintptr {
	var pad [64]byte
	_ = pad
	return getFP()
}

//go:noinline
func fpOuter() *uintptr {
	var pad [64]byte
	_ = pad
	return fpCaller()
}

//go:noinline
func fpSelfAndChild() (self uintptr, childSaved uintptr) {
	var pad [64]byte
	_ = pad
	self = uintptr(unsafe.Pointer(getFP()))
	childSaved = *fpCaller()
	return self, childSaved
}

func TestGetFPPointsAtCallerFrame(t *testing.T) {
	fp := fpOuter()
	if fp == nil {
		t.Fatal("getFP() = nil")
	}
	if uintptr(unsafe.Pointer(fp))%8 != 0 {
		t.Fatalf("frame pointer %p is not 8-byte aligned", fp)
	}
	if saved := *fp; saved == 0 || saved%8 != 0 {
		t.Fatalf("saved frame pointer %#x is not an 8-byte aligned address", saved)
	}
	// The word above the frame pointer is the return address of fpOuter's call
	// to fpCaller, so it must point inside fpOuter.
	ret := *(*uintptr)(unsafe.Add(unsafe.Pointer(fp), 8))
	fn := runtime.FuncForPC(ret)
	if fn == nil {
		t.Fatalf("return address %#x is not a code address", ret)
	}
	if got, want := fn.Name(), "plan9.local/amd64_arm64/getFP.fpOuter"; got != want {
		t.Fatalf("return address %#x is in %q, want %q", ret, got, want)
	}
}

// Calling getFP one frame higher must report the test function's own frame.
func TestGetFPFromDirectCaller(t *testing.T) {
	fp := fpCaller()
	ret := *(*uintptr)(unsafe.Add(unsafe.Pointer(fp), 8))
	fn := runtime.FuncForPC(ret)
	if fn == nil {
		t.Fatalf("return address %#x is not a code address", ret)
	}
	if got, want := fn.Name(), "plan9.local/amd64_arm64/getFP.TestGetFPFromDirectCaller"; got != want {
		t.Fatalf("return address %#x is in %q, want %q", ret, got, want)
	}
}

// The frame pointer a callee saves at its prologue is the frame pointer of its
// caller, so the two independent readings must agree exactly.
func TestGetFPSavedFrameMatchesCaller(t *testing.T) {
	growStack(512)
	self, childSaved := fpSelfAndChild()
	if self == 0 || childSaved == 0 {
		t.Fatalf("frame pointers %#x and %#x, want non-zero", self, childSaved)
	}
	if childSaved != self {
		t.Fatalf("frame pointer saved by the callee = %#x, want the caller's %#x", childSaved, self)
	}
}

func BenchmarkGetFP(b *testing.B) {
	var fp *uintptr
	for i := 0; i < b.N; i++ {
		fp = getFP()
	}
	if fp == nil {
		b.Fatal("getFP() = nil")
	}
}
