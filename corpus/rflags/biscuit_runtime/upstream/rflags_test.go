package runtime

import "testing"

// Reference: PUSHFQ/POPQ reads RFLAGS. Architecturally reserved bits:
// bit 1 is always 1; bits 3 and 5 are always 0.
func TestRflags(t *testing.T) {
	r := rflags()
	if r&2 == 0 {
		t.Fatalf("rflags = %#x, want bit 1 set", r)
	}
	if r&8 != 0 {
		t.Fatalf("rflags = %#x, want bit 3 clear", r)
	}
	if r&32 != 0 {
		t.Fatalf("rflags = %#x, want bit 5 clear", r)
	}
	if r&512 == 0 {
		t.Fatalf("rflags = %#x, want IF (bit 9) set", r)
	}
}

func BenchmarkRflags(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rflags()
	}
}
