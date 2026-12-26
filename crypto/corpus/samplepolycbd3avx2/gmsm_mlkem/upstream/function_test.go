// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field_amd64_test.go, field_arm64_test.go.

//go:build amd64 && !purego

package mlkem

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func requireAVX2(t testing.TB) {
	t.Helper()
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Skipf("cannot check AVX2 support: %v", err)
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(name) != "flags" {
			continue
		}
		count++
		if !slices.Contains(strings.Fields(value), "avx2") {
			t.Skip("AVX2 is required")
		}
	}
	if count == 0 {
		t.Skip("no CPU flags available")
	}
}

// Adapted from mlkem/field_arm64_test.go (TestSamplePolyCBD3NEONMatchesGeneric).
func TestSamplePolyCBD3AVX2MatchesGeneric(t *testing.T) {
	requireAVX2(t)
	for iter := 0; iter < 100; iter++ {
		var seed [32]byte
		for i := range seed {
			seed[i] = byte(iter*31 + i)
		}

		// Build 192-byte input for eta=3
		var B [192]byte
		for i := 0; i < 192; i++ {
			B[i] = byte((seed[i%32] + byte(i)) ^ 0x55)
		}

		// Compute via AVX2 path
		gotAVX2 := ringElement{}
		samplePolyCBD3AVX2(&gotAVX2, &B)

		// Compute via generic path
		wantGeneric := samplePolyCBDGeneric(B[:], 3)

		// Compare all coefficients
		for i := range gotAVX2 {
			if gotAVX2[i] != wantGeneric[i] {
				t.Fatalf("iter=%d coeff=%d: samplePolyCBD3AVX2 mismatch: got=%d want=%d", iter, i, gotAVX2[i], wantGeneric[i])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkSamplePolyCBD3, AVX2).
func BenchmarkSamplePolyCBD3AVX2(b *testing.B) {
	requireAVX2(b)

	var B [192]byte
	copy(B[:], benchCBDBytes(len(B)))
	var f ringElement
	b.ReportAllocs()
	b.SetBytes(192)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		samplePolyCBD3AVX2(&f, &B)
	}
	benchCBDSink = f
}
