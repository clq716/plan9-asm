// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from encoder_amd64_test.go.

//go:build amd64 && !purego

package mldsa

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

// Adapted from mldsa/encoder_amd64_test.go (TestSimpleBitPack6BitsHighBitsGamma88AVX2).
func TestSimpleBitPack6BitsHighBitsGamma88AVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		r := randomRingElement()

		var got [encodingSize6]byte
		simpleBitPack6BitsHighBitsGamma88AVX2(&got[0], &r[0])

		var want [encodingSize6]byte
		simpleBitPack6BitsHighBitsGeneric(want[:], &r, gamma2QMinus1Div88)

		if got != want {
			t.Fatalf("simpleBitPack6BitsHighBitsGamma88AVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/encoder_amd64_test.go (BenchmarkSimpleBitPack6BitsHighBitsGamma88, AVX2).
func BenchmarkSimpleBitPack6BitsHighBitsGamma88AVX2(b *testing.B) {
	requireAVX2(b)
	r := randomRingElement()
	var out [encodingSize6]byte

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleBitPack6BitsHighBitsGamma88AVX2(&out[0], &r[0])
	}
	benchmarkSimpleBitPack6Sink = out
}
