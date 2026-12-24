package delveasm

import "testing"

func TestAsmFuncReturnsDeref(t *testing.T) {
	for _, want := range []int{0, 1, -1, 42, 1 << 62, -(1 << 62), 1<<63 - 1, -1 << 63} {
		x := want
		if got := asmFunc(&x); got != want {
			t.Fatalf("asmFunc(&%d) = %d, want %d", want, got, want)
		}
	}
}

// The pointer must be dereferenced on every call, not the first value cached.
func TestAsmFuncReadsThroughPointer(t *testing.T) {
	x := 7
	p := &x
	if got := asmFunc(p); got != 7 {
		t.Fatalf("asmFunc(&x) = %d, want 7", got)
	}
	x = 9
	if got := asmFunc(p); got != 9 {
		t.Fatalf("asmFunc(&x) after x = 9: %d, want 9", got)
	}
	other := -3
	if got := asmFunc(&other); got != -3 {
		t.Fatalf("asmFunc(&other) = %d, want -3", got)
	}
	if got := asmFunc(p); got != 9 {
		t.Fatalf("asmFunc(&x) after the other call: %d, want 9", got)
	}
}

func BenchmarkAsmFunc(b *testing.B) {
	x := 42
	var got int
	for i := 0; i < b.N; i++ {
		got = asmFunc(&x)
	}
	if got != 42 {
		b.Fatalf("asmFunc(&x) = %d, want 42", got)
	}
}
