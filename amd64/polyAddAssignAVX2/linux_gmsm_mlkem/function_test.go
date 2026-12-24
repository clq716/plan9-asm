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

// Adapted from mlkem/field_amd64_test.go (TestPolyAddAssignAVX2Correctness).
func TestPolyAddAssignAVX2Correctness(t *testing.T) {
	requireAVX2(t)

	for iter := 0; iter < 100; iter++ {
		dst := randomRingElement()
		src := randomRingElement()

		got := dst
		want := dst

		polyAddAssignAVX2(&got, &src)
		polyAddAssignGeneric(&want, &src)

		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("iter=%d idx=%d: polyAddAssign mismatch: got=%d want=%d", iter, i, got[i], want[i])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolyAddAssignAVX2Zero).
func TestPolyAddAssignAVX2Zero(t *testing.T) {
	requireAVX2(t)

	dst := randomRingElement()
	var src ringElement // zero polynomial

	got := dst
	want := dst

	polyAddAssignAVX2(&got, &src)
	polyAddAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("zero add: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolyAddAssignAVX2MaxBoundary).
func TestPolyAddAssignAVX2MaxBoundary(t *testing.T) {
	requireAVX2(t)

	var dst, src ringElement
	for i := range dst {
		dst[i] = q - 1
		src[i] = q - 1
	}

	got := dst
	want := dst

	polyAddAssignAVX2(&got, &src)
	polyAddAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("max boundary: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		// Result should be (q-1)+(q-1) mod q = q-2
		expected := 2 * (q - 1) % q
		if got[i] != fieldElement(expected) {
			t.Fatalf("max boundary: idx=%d: got=%d expected=%d", i, got[i], expected)
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolyAddAssignAVX2Idempotence).
func TestPolyAddAssignAVX2Idempotence(t *testing.T) {
	requireAVX2(t)

	src := randomRingElement()

	got := src
	want := src

	polyAddAssignAVX2(&got, &got)      // dst[i] += dst[i]
	polyAddAssignGeneric(&want, &want) // want[i] = fieldAdd(want[i], want[i])

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("idempotence: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkPolyAddAssign, AVX2).
func BenchmarkPolyAddAssignAVX2(b *testing.B) {
	requireAVX2(b)

	dst := randomRingElement()
	src := randomRingElement()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dst2 := dst
		polyAddAssignAVX2(&dst2, &src)
	}
}
