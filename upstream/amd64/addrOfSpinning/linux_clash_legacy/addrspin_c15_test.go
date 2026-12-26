package sync

import "testing"

func TestAddrOfSpinning(t *testing.T) {
	p := addrOfSpinning()
	if p == nil {
		t.Fatal("addrOfSpinning() = nil")
	}
	q := addrOfSpinning()
	if p != q {
		t.Fatalf("unstable address: %p != %p", p, q)
	}
	// The pointer targets the runtime scheduler's spinning slot; reading it
	// must be safe.
	_ = *p
}

func BenchmarkAddrOfSpinning(b *testing.B) {
	var last *int32
	for i := 0; i < b.N; i++ {
		last = addrOfSpinning()
	}
	if last == nil {
		b.Fatal("nil")
	}
}
