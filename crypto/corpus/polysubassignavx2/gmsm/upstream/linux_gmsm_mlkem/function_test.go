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

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2Correctness).
func TestPolySubAssignAVX2Correctness(t *testing.T) {
	requireAVX2(t)

	for iter := 0; iter < 100; iter++ {
		dst := randomRingElement()
		src := randomRingElement()

		got := dst
		want := dst

		polySubAssignAVX2(&got, &src)
		polySubAssignGeneric(&want, &src)

		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("iter=%d idx=%d: polySubAssign mismatch: got=%d want=%d", iter, i, got[i], want[i])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2ZeroMinusZero).
func TestPolySubAssignAVX2ZeroMinusZero(t *testing.T) {
	requireAVX2(t)

	var dst, src ringElement // both zero

	got := dst
	want := dst

	polySubAssignAVX2(&got, &src)
	polySubAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("zero-zero: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		if got[i] != 0 {
			t.Fatalf("zero-zero: idx=%d: expected 0, got=%d", i, got[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2SameMinusSame).
func TestPolySubAssignAVX2SameMinusSame(t *testing.T) {
	requireAVX2(t)

	src := randomRingElement()

	got := src
	want := src

	polySubAssignAVX2(&got, &got) // dst[i] -= dst[i]
	polySubAssignGeneric(&want, &want)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("same-same: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		if got[i] != 0 {
			t.Fatalf("same-same: idx=%d: expected 0, got=%d", i, got[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2MaxMinusZero).
func TestPolySubAssignAVX2MaxMinusZero(t *testing.T) {
	requireAVX2(t)

	var dst ringElement
	var src ringElement // zero
	for i := range dst {
		dst[i] = q - 1
	}

	got := dst
	want := dst

	polySubAssignAVX2(&got, &src)
	polySubAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("max-zero: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		if got[i] != q-1 {
			t.Fatalf("max-zero: idx=%d: expected %d, got=%d", i, q-1, got[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2ZeroMinusMax).
func TestPolySubAssignAVX2ZeroMinusMax(t *testing.T) {
	requireAVX2(t)

	var dst ringElement // zero
	var src ringElement
	for i := range src {
		src[i] = q - 1
	}

	got := dst
	want := dst

	polySubAssignAVX2(&got, &src)
	polySubAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("zero-max: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		// 0 - (q-1) should be (0 - (q-1) + q) mod q = 1
		expected := fieldElement((0 - (q - 1) + q) % q)
		if got[i] != expected {
			t.Fatalf("zero-max: idx=%d: expected %d, got=%d", i, expected, got[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestPolySubAssignAVX2MaxMinusMax).
func TestPolySubAssignAVX2MaxMinusMax(t *testing.T) {
	requireAVX2(t)

	var dst, src ringElement
	for i := range dst {
		dst[i] = q - 1
		src[i] = q - 1
	}

	got := dst
	want := dst

	polySubAssignAVX2(&got, &src)
	polySubAssignGeneric(&want, &src)

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("max-max: idx=%d: got=%d want=%d", i, got[i], want[i])
		}
		if got[i] != 0 {
			t.Fatalf("max-max: idx=%d: expected 0, got=%d", i, got[i])
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkPolySubAssign, AVX2).
func BenchmarkPolySubAssignAVX2(b *testing.B) {
	requireAVX2(b)

	dst := randomRingElement()
	src := randomRingElement()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dst2 := dst
		polySubAssignAVX2(&dst2, &src)
	}
}
