// Copyright © 2018 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

package main

import (
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

func TestAsmFunTwiceClosureBody(t *testing.T) {
	// The closure function value must resolve to the target assembly entry.
	fn := NewTwiceFunClosure(1)
	if got, want := reflect.ValueOf(fn).Pointer(), asmFunTwiceClosureAddr(); got != want {
		t.Fatalf("closure code pointer %#x != asmFunTwiceClosureAddr() %#x", got, want)
	}
	if name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name(); !contains(name, "asmFunTwiceClosureBody") {
		t.Fatalf("closure PC does not resolve to asmFunTwiceClosureBody: %q", name)
	}

	// Upstream example: NewTwiceFunClosure(1) returns 2, 4, 8 on successive calls.
	f1 := NewTwiceFunClosure(1)
	for i, want := range []int{2, 4, 8, 16, 32} {
		if got := f1(); got != want {
			t.Fatalf("upstream sequence call %d: got %d want %d", i, got, want)
		}
	}

	// Different captured values, via upstream constructor, including negatives and zero.
	for _, x := range []int{0, 1, 2, 3, 7, 10, -1, -7, 1 << 20} {
		fn := NewTwiceFunClosure(x)
		want := x
		for call := 0; call < 4; call++ {
			want *= 2
			if got := fn(); got != want {
				t.Fatalf("capture %d call %d: got %d want %d", x, call, got, want)
			}
		}
	}

	// The closure context (FunTwiceClosure.X at offset 8(DX)) is updated in place.
	p := &FunTwiceClosure{F: asmFunTwiceClosureAddr(), X: 21}
	fp := ptrToFunc(unsafe.Pointer(p))
	if got := fp(); got != 42 || p.X != 42 {
		t.Fatalf("direct closure body: result=%d ctx.X=%d want 42/42", got, p.X)
	}
	if got := fp(); got != 84 || p.X != 84 {
		t.Fatalf("direct closure body second call: result=%d ctx.X=%d want 84/84", got, p.X)
	}
	if got := fp(); got != 168 || p.X != 168 {
		t.Fatalf("direct closure body third call: result=%d ctx.X=%d want 168/168", got, p.X)
	}

	// Two closures with different captures keep independent state.
	fa, fb := NewTwiceFunClosure(5), NewTwiceFunClosure(9)
	if a, b := fa(), fb(); a != 10 || b != 18 {
		t.Fatalf("interleaved first: %d/%d want 10/18", a, b)
	}
	if a, b := fa(), fb(); a != 20 || b != 36 {
		t.Fatalf("interleaved second: %d/%d want 20/36", a, b)
	}

	// Closure construction must reuse the same target address each time.
	if a, b := NewTwiceFunClosure(3), NewTwiceFunClosure(4); reflect.ValueOf(a).Pointer() != reflect.ValueOf(b).Pointer() {
		t.Fatalf("closure code pointers differ between constructions")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

var sinkInt int

func BenchmarkAsmFunTwiceClosureBodyViaCaller(b *testing.B) {
	fn := NewTwiceFunClosure(1)
	b.ReportAllocs()
	b.ResetTimer()
	v := 0
	for i := 0; i < b.N; i++ {
		v ^= fn()
	}
	sinkInt = v
}
