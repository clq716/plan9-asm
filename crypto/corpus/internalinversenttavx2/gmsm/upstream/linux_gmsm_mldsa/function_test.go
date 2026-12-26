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

// Adapted from mldsa/field_amd64_test.go (TestInternalInverseNTTAVX2).
func TestInternalInverseNTTAVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		r := randomRingElement()

		// Convert to NTT representation
		nttForm := r
		internalNTTGeneric(&nttForm)

		// Test AVX2 version
		got := nttElement(nttForm)
		internalInverseNTTAVX2(&got)

		// Test generic version
		want := nttElement(nttForm)
		internalInverseNTTGeneric(&want)

		if got != want {
			t.Logf("want: %v", want)
			t.Logf("got:  %v", got)
			t.Fatalf("internalInverseNTTAVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/field_bench_amd64_test.go (BenchmarkInverseNTT, AVX2).
func BenchmarkInternalInverseNTTAVX2(b *testing.B) {
	requireAVX2(b)
	r := randomRingElement()
	input := nttElement(r)
	internalNTTGeneric((*ringElement)(&input))

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got := input
		internalInverseNTTAVX2(&got)
		benchmarkInverseNTTSink = got
	}
}
