//go:build linux && (amd64 || arm64) && go1.25 && !go1.28

package log

import (
	"runtime"
	"testing"
)

func TestFastClockG0LayoutRejectsWrongM(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	m := runtimeGetm()
	for _, bogus := range []uintptr{0, 1, m + 8} {
		if g0LayoutOK(bogus) {
			t.Fatalf("g0LayoutOK(%#x) accepted a wrong m; got %#x", bogus, m)
		}
	}
}

func TestCurrentLayout(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !g0LayoutOK(runtimeGetm()) {
		t.Fatal("incompatible Go runtime layout")
	}
}

var sink bool

func BenchmarkLayout(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	m := runtimeGetm()
	if !g0LayoutOK(m) {
		b.Fatal("incompatible Go runtime layout")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = g0LayoutOK(m)
	}
}
