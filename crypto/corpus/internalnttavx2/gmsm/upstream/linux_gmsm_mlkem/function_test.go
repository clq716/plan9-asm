// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field_amd64_test.go.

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

// Adapted from mlkem/field_amd64_test.go (TestASMForwardNTTMatchesMontgomery).
func TestASMForwardNTTMatchesMontgomery(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 200; i++ {
		in := randomRingElement()
		got := in
		want := in

		internalNTTAVX2(&got)
		internalMontNTT(&want)

		for j := range got {
			if got[j] != want[j] {
				t.Fatalf("iter=%d idx=%d: forward NTT mismatch: got=%d want=%d", i, j, got[j], want[j])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkNTTForward, AVX2).
func BenchmarkInternalNTTAVX2(b *testing.B) {
	requireAVX2(b)

	elem := randomRingElement()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		elem2 := elem
		internalNTTAVX2(&elem2)
	}
}
