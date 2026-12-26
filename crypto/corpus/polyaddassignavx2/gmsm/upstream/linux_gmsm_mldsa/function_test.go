// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field_amd64_test.go, field_bench_amd64_test.go.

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

// Adapted from mldsa/field_amd64_test.go (TestPolyAddAssignAVX2).
func TestPolyAddAssignAVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		left := randomRingElement()
		right := randomRingElement()

		got := left
		polyAddAssignAVX2(&got[0], &right[0])

		want := left
		polyAddGeneric(&want, &right)
		if got != want {
			t.Fatalf("polyAddAssignAVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/field_bench_amd64_test.go (BenchmarkPolyAdd, AVX2).
func BenchmarkPolyAddAssignAVX2(b *testing.B) {
	requireAVX2(b)
	left := randomRingElement()
	right := randomRingElement()
	var out ringElement

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out = left
		polyAddAssignAVX2(&out[0], &right[0])
	}
	benchmarkPolyRingSink = out
}
