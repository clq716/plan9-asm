// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field_amd64_test.go.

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

// Adapted from mldsa/field_amd64_test.go (TestNttMatRowVecMulAVX2NonPositiveLen).
func TestNttMatRowVecMulAVX2NonPositiveLen(t *testing.T) {
	requireAVX2(t)

	vec := nttElement(randomRingElement())
	matRow := nttElement(randomRingElement())

	// A non-positive length must leave dst untouched instead of underflowing
	// the accumulate counter into a near-infinite loop.
	for _, length := range []int{0, -1} {
		dst := nttElement(randomRingElement())
		want := dst
		nttMatRowVecMulAVX2(&dst, &vec, &matRow, length)
		if dst != want {
			t.Fatalf("nttMatRowVecMulAVX2(len=%d) modified dst", length)
		}
	}

	// The guard must not disturb the normal path.
	got := nttElement(randomRingElement())
	want := nttElement(randomRingElement())
	nttMatRowVecMulAVX2(&got, &vec, &matRow, 1)
	nttMatRowVecMulGeneric(&want, &vec, &matRow, 1)
	if got != want {
		t.Fatal("nttMatRowVecMulAVX2(len=1) mismatch with generic")
	}
}

// The normal single-row case in TestNttMatRowVecMulAVX2NonPositiveLen.
func BenchmarkNttMatRowVecMulAVX2(b *testing.B) {
	requireAVX2(b)
	vec := nttElement(randomRingElement())
	matRow := nttElement(randomRingElement())
	var dst nttElement
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nttMatRowVecMulAVX2(&dst, &vec, &matRow, 1)
	}
}
