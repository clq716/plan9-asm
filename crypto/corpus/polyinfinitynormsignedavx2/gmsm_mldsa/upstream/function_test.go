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

// Adapted from mldsa/field_amd64_test.go (TestPolyInfinityNormSignedAVX2).
func TestPolyInfinityNormSignedAVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		var a [n]int32
		r := randomRingElement()
		for j := range a {
			a[j] = int32(r[j]) - int32(qMinus1Div2)
		}
		got := int(polyInfinityNormSignedAVX2(&a[0]))
		want := polyInfinityNormSignedGeneric(&a, 0)
		if got != want {
			t.Fatalf("polyInfinityNormSignedAVX2 mismatch on iteration %d: got %d want %d", i, got, want)
		}
	}
}

// Adapted from mldsa/field_bench_amd64_test.go (BenchmarkPolyInfinityNormSigned, AVX2).
func BenchmarkPolyInfinityNormSignedAVX2(b *testing.B) {
	requireAVX2(b)
	var a [n]int32
	r := randomRingElement()
	for i := range a {
		a[i] = int32(r[i]) - int32(qMinus1Div2)
	}

	b.ReportAllocs()

	var out uint32
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out = polyInfinityNormSignedAVX2(&a[0])
	}
	benchmarkNormSink = out
}
