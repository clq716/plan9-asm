package parquet

import (
	"bytes"
	"math/rand"
	"os"
	"testing"
)

// TestBoundaryInputs uses few distinct upper halves, so the lower half often decides.
func TestBoundaryInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(128))
	for n := 1; n <= 130; n++ {
		for trial := 0; trial < 20; trial++ {
			a := make([][16]byte, n)
			for i := range a {
				rng.Read(a[i][:])
				if trial%2 == 0 {
					copy(a[i][:8], bytes.Repeat([]byte{byte(0x7f + rng.Intn(2))}, 8))
				}
				if trial%4 == 0 {
					copy(a[i][8:15], bytes.Repeat([]byte{0x80}, 7))
				}
				if hasAVX512MinMaxBE128 {
					a[i][9] = 0 // See TestKnownUpstreamDefect.
				}
			}
			want := a[0]
			for _, v := range a {
				if bytes.Compare(v[:], want[:]) < 0 {
					want = v
				}
			}
			if got := minBE128(a); !bytes.Equal(got, want[:]) {
				t.Fatalf("n=%d trial=%d got=%x want=%x", n, trial, got, want)
			}
		}
	}
}

// TestKnownUpstreamDefect records a defect of the archived assembly, which stays as published.
// Upstream defines bswap128lo as 0x08080A0B0C0D0E0F instead of 0x08090A0B0C0D0E0F, so the
// AVX-512 path never looks at byte 9 and can return a wrong value. The scalar path is correct.
func TestKnownUpstreamDefect(t *testing.T) {
	info, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Skip("cannot determine CPU capabilities")
	}
	saved := hasAVX512MinMaxBE128
	defer func() { hasAVX512MinMaxBE128 = saved }()
	a := make([][16]byte, 16)
	for i := range a {
		a[i][9] = 1
	}
	a[5][9] = 0
	hasAVX512MinMaxBE128 = false
	if got := minBE128(a); !bytes.Equal(got, a[5][:]) {
		t.Fatalf("scalar path: got %x want %x", got, a[5])
	}
	for _, feature := range []string{"avx512f", "avx512vl", "avx512bw", "avx512dq"} {
		if !bytes.Contains(info, []byte(feature)) {
			t.Skipf("missing CPU feature %s", feature)
		}
	}
	hasAVX512MinMaxBE128 = true
	if got := minBE128(a); bytes.Equal(got, a[5][:]) {
		t.Fatal("byte 9 is compared now: remove this test and the exception in TestBoundaryInputs")
	}
}
