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

// Adapted from mldsa/field_amd64_test.go (TestDecomposeSubToR0Gamma88AVX2).
func TestDecomposeSubToR0Gamma88AVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		w := randomRingElement()
		cs2 := randomRingElement()

		var got [n]int32
		decomposeSubToR0Gamma88AVX2(&w[0], &cs2[0], &got[0])

		var want [n]int32
		decomposeSubToR0Generic(&want, &w, &cs2, gamma2QMinus1Div88)

		if got != want {
			t.Fatalf("decomposeSubToR0Gamma88AVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/field_bench_amd64_test.go (BenchmarkDecomposeSubToR0, AVX2).
func BenchmarkDecomposeSubToR0Gamma88AVX2(b *testing.B) {
	requireAVX2(b)
	w := randomRingElement()
	cs2 := randomRingElement()
	var out [n]int32

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decomposeSubToR0Gamma88AVX2(&w[0], &cs2[0], &out[0])
	}
	benchmarkR0Sink = out
}
