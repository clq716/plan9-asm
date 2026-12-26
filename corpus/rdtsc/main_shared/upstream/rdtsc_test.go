package main

import "testing"

// rdtsc reads the platform cycle counter (RDTSC on amd64, CNTVCT_EL0 on
// arm64). Expectations: monotonically non-decreasing and strictly
// increasing over a busy computation.
func TestRdtsc(t *testing.T) {
	t0 := rdtsc()
	if t0 == 0 {
		t.Fatal("rdtsc returned 0")
	}
	var acc uint64
	for i := 0; i < 1000000; i++ {
		acc += uint64(i)
	}
	if acc == 0xdeadbeef {
		t.Fatal("impossible")
	}
	t1 := rdtsc()
	if t1 < t0 {
		t.Fatalf("counter went backwards: %d then %d", t0, t1)
	}
	if t1 == t0 {
		t.Fatal("counter did not advance over a busy loop")
	}
	t2 := rdtsc()
	if t2 < t1 {
		t.Fatalf("counter not monotonic: %d then %d", t1, t2)
	}
}

func BenchmarkRdtsc(b *testing.B) {
	var sink uint64
	for i := 0; i < b.N; i++ {
		sink = rdtsc()
	}
	_ = sink
}
