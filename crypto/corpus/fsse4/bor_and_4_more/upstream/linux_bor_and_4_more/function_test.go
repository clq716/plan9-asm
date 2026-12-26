// Adapted from 0xPolygon/bor/src/crypto/blake2b/blake2b_f_test.go for the isolated assembly entry.
package blake2b

import "testing"

type testVector struct {
	hIn    [8]uint64
	m      [16]uint64
	c      [2]uint64
	f      bool
	rounds uint32
	hOut   [8]uint64
}

// https://tools.ietf.org/html/rfc7693#appendix-A
var testVectorsF = []testVector{
	{
		hIn: [8]uint64{
			0x6a09e667f2bdc948, 0xbb67ae8584caa73b,
			0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
			0x510e527fade682d1, 0x9b05688c2b3e6c1f,
			0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
		},
		m: [16]uint64{
			0x0000000000636261, 0x0000000000000000, 0x0000000000000000,
			0x0000000000000000, 0x0000000000000000, 0x0000000000000000,
			0x0000000000000000, 0x0000000000000000, 0x0000000000000000,
			0x0000000000000000, 0x0000000000000000, 0x0000000000000000,
			0x0000000000000000, 0x0000000000000000, 0x0000000000000000,
			0x0000000000000000,
		},
		c:      [2]uint64{3, 0},
		f:      true,
		rounds: 12,
		hOut: [8]uint64{
			0x0D4D1C983FA580BA, 0xE9F6129FB697276A, 0xB7C45A68142F214C,
			0xD1A2FFDB6FBB124B, 0x2D79AB2A39C5877D, 0x95CC3345DED552C2,
			0x5A92F1DBA88AD318, 0x239900D4ED8623B9,
		},
	},
}

func TestFSSE4(t *testing.T) {
	if !available {
		t.Skip("requires SSSE3 and SSE4.1")
	}
	for i, v := range testVectorsF {
		h := v.hIn
		var flag uint64
		if v.f {
			flag = ^uint64(0)
		}
		fSSE4(&h, &v.m, v.c[0], v.c[1], flag, uint64(v.rounds))
		if h != v.hOut {
			t.Errorf("vector %d, got %#x, want %#x", i, h, v.hOut)
		}
	}
}

func BenchmarkFSSE4(b *testing.B) {
	if !available {
		b.Skip("requires SSSE3 and SSE4.1")
	}
	v := testVectorsF[0]
	h := v.hIn
	var flag uint64
	if v.f {
		flag = ^uint64(0)
	}
	b.SetBytes(128)
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		fSSE4(&h, &v.m, v.c[0], v.c[1], flag, uint64(v.rounds))
	}
}
