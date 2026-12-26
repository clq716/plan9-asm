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

// Adapted from mlkem/field_amd64_test.go (TestRingDecodeAndDecompress4AVX2MatchesGenericRandom).
func TestRingDecodeAndDecompress4AVX2MatchesGenericRandom(t *testing.T) {
	requireAVX2(t)

	for iter := 0; iter < 1000; iter++ {
		var b [encodingSize4]byte
		for i := range b {
			b[i] = byte(iter*131+i*17+7) & 0xFF
		}

		var got, want ringElement
		ringDecodeAndDecompress4AVX2(&b, &got)
		ringDecodeAndDecompress4Generic(&b, &want)

		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("iter=%d coeff=%d: mismatch got=%d want=%d", iter, i, got[i], want[i])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestRingDecodeAndDecompress4AVX2MatchesGenericEdgePatterns).
func TestRingDecodeAndDecompress4AVX2MatchesGenericEdgePatterns(t *testing.T) {
	requireAVX2(t)

	patterns := []struct {
		name string
		fill func(i int) byte
	}{
		{
			name: "all-zero",
			fill: func(i int) byte { return 0x00 },
		},
		{
			name: "all-ones",
			fill: func(i int) byte { return 0xFF },
		},
		{
			name: "alternating-0x00-0xFF",
			fill: func(i int) byte {
				if i%2 == 0 {
					return 0x00
				}
				return 0xFF
			},
		},
		{
			name: "low-nibble-only",
			fill: func(i int) byte { return 0x0F },
		},
		{
			name: "high-nibble-only",
			fill: func(i int) byte { return 0xF0 },
		},
		{
			name: "ascending",
			fill: func(i int) byte { return byte(i) },
		},
	}

	for _, tc := range patterns {
		t.Run(tc.name, func(t *testing.T) {
			var b [encodingSize4]byte
			for i := range b {
				b[i] = tc.fill(i)
			}

			var got, want ringElement
			ringDecodeAndDecompress4AVX2(&b, &got)
			ringDecodeAndDecompress4Generic(&b, &want)

			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("pattern=%s coeff=%d: mismatch got=%d want=%d",
						tc.name, i, got[i], want[i])
				}
			}
		})
	}
}

// Adapted from mlkem/field_amd64_test.go (TestRingDecodeAndDecompress4AVX2MatchesGenericExhaustiveSingleByte).
func TestRingDecodeAndDecompress4AVX2MatchesGenericExhaustiveSingleByte(t *testing.T) {
	requireAVX2(t)

	// Fill entire input with a single repeated byte value and test all 256 values.
	for v := 0; v < 256; v++ {
		var b [encodingSize4]byte
		for i := range b {
			b[i] = byte(v)
		}

		var got, want ringElement
		ringDecodeAndDecompress4AVX2(&b, &got)
		ringDecodeAndDecompress4Generic(&b, &want)

		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("byte=0x%02x coeff=%d: mismatch got=%d want=%d", v, i, got[i], want[i])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkRingDecodeAndDecompress4, AVX2).
func BenchmarkRingDecodeAndDecompress4AVX2(b *testing.B) {
	requireAVX2(b)
	var input [encodingSize4]byte
	for i := range input {
		input[i] = byte(i*131 + 17)
	}

	var f ringElement
	b.ReportAllocs()
	b.SetBytes(encodingSize4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ringDecodeAndDecompress4AVX2(&input, &f)
	}
	benchDecodeSink = f[0]
}
