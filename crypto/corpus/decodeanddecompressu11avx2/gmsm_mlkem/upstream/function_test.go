// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field_amd64_test.go, field_arm64_test.go.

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

// Adapted from mlkem/field_arm64_test.go (TestDecodeAndDecompressU11NEONMatchesGeneric).
func TestDecodeAndDecompressU11AVX2MatchesGeneric(t *testing.T) {
	requireAVX2(t)
	for iter := 0; iter < 64; iter++ {
		got := make([]ringElement, k1024)
		want := make([]ringElement, k1024)
		c := benchCiphertextBytes(encodingSize11 * len(got))
		for i := range c {
			c[i] ^= byte(iter*29 + i)
		}

		decodeAndDecompressU11AVX2(got, c)
		decodeAndDecompressU11Generic(want, c)

		for i := range got {
			for j := range got[i] {
				if got[i][j] != want[i][j] {
					t.Fatalf("iter=%d poly=%d coeff=%d: decodeAndDecompressU11AVX2 mismatch: got=%d want=%d", iter, i, j, got[i][j], want[i][j])
				}
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkDecodeAndDecompressU11, AVX2).
func BenchmarkDecodeAndDecompressU11AVX2(b *testing.B) {
	requireAVX2(b)

	dst := make([]ringElement, k1024)
	c := benchCiphertextBytes(encodingSize11 * len(dst))
	b.ReportAllocs()
	b.SetBytes(int64(len(c)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeAndDecompressU11AVX2(dst, c)
	}
	benchDecodeSink = dst[0][0]
}
