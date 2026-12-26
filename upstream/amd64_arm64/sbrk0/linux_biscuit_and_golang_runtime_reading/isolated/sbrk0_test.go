package runtime

import "testing"

// Reference: sbrk0 is brk(NULL) - returns the current program break.
func TestSbrk0(t *testing.T) {
	b1 := sbrk0()
	b2 := sbrk0()
	if b1 == 0 {
		t.Fatal("sbrk0() = 0, want the current program break")
	}
	if b2 < b1 {
		t.Fatalf("sbrk0() regressed: %d < %d", b2, b1)
	}
}

func BenchmarkSbrk0(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sbrk0()
	}
}
