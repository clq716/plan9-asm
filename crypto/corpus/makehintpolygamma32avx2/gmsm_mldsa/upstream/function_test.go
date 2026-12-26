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

// Adapted from mldsa/field_amd64_test.go (TestMakeHintPolyGamma32AVX2).
func TestMakeHintPolyGamma32AVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 64; i++ {
		ct0 := randomRingElement()
		cs2 := randomRingElement()
		w := randomRingElement()

		var got ringElement
		makeHintPolyGamma32AVX2(&ct0[0], &cs2[0], &w[0], &got[0])

		var want ringElement
		for j := range n {
			want[j] = makeHint(ct0[j], cs2[j], w[j], gamma2QMinus1Div32)
		}

		if got != want {
			t.Fatalf("makeHintPolyGamma32AVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/field_bench_amd64_test.go (BenchmarkMakeHintPoly, AVX2).
func BenchmarkMakeHintPolyGamma32AVX2(b *testing.B) {
	requireAVX2(b)
	ct0 := randomRingElement()
	cs2 := randomRingElement()
	w := randomRingElement()
	var out ringElement

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		makeHintPolyGamma32AVX2(&ct0[0], &cs2[0], &w[0], &out[0])
	}
	benchmarkHintSink = out
}
