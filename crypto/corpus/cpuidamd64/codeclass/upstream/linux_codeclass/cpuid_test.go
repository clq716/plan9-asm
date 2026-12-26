//go:build amd64

// Test of cpuidAmd64(params *uint32): params[0] = leaf, params[2] = subleaf
// on entry; on return params[0..3] = EAX/EBX/ECX/EDX. Fixed expectations for
// the verification host.
package chacha20

import "testing"

func TestCpuidAmd64(t *testing.T) {
	var p [4]uint32
	p[0] = 1 // leaf
	p[2] = 0 // subleaf
	cpuidAmd64(&p[0])
	if p[3]&(1<<26) == 0 {
		t.Fatal("EDX bit 26 (SSE2) not set, want set on x86-64")
	}
	if p[2]&1 == 0 {
		t.Fatal("ECX bit 0 (SSE3) not set, want set on the verification host")
	}
	var q [4]uint32
	q[0] = 0
	cpuidAmd64(&q[0])
	if q[1] == 0 || q[3] == 0 {
		t.Fatalf("leaf 0 vendor registers zero: %v", q)
	}
}

func BenchmarkCpuidAmd64(b *testing.B) {
	var p [4]uint32
	p[0] = 1
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cpuidAmd64(&p[0])
	}
}
