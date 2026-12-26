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

// Adapted from mlkem/field_amd64_test.go (TestRingCompressAndEncode11AVX2MatchesGenericRandom).
func TestRingCompressAndEncode11AVX2MatchesGenericRandom(t *testing.T) {
	requireAVX2(t)

	for iter := 0; iter < 1000; iter++ {
		f := randomRingElement()

		var got [encodingSize11]byte
		var want [encodingSize11]byte
		ringCompressAndEncode11AVX2(got[:], &f)
		ringCompressAndEncode11Generic(want[:], &f)

		if got != want {
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("iter=%d byte=%d: mismatch got=%02x want=%02x", iter, i, got[i], want[i])
				}
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (TestRingCompressAndEncode11AVX2MatchesGenericEdgePatterns).
func TestRingCompressAndEncode11AVX2MatchesGenericEdgePatterns(t *testing.T) {
	requireAVX2(t)

	patterns := []struct {
		name string
		fill func(i int) fieldElement
	}{
		{
			name: "all-zero",
			fill: func(i int) fieldElement { return 0 },
		},
		{
			name: "all-max",
			fill: func(i int) fieldElement { return q - 1 },
		},
		{
			name: "alternating-zero-max",
			fill: func(i int) fieldElement {
				if i%2 == 0 {
					return 0
				}
				return q - 1
			},
		},
		{
			name: "ascending-mod-q",
			fill: func(i int) fieldElement { return fieldElement(i % int(q)) },
		},
	}

	for _, tc := range patterns {
		t.Run(tc.name, func(t *testing.T) {
			var f ringElement
			for i := range f {
				f[i] = tc.fill(i)
			}

			var got [encodingSize11]byte
			var want [encodingSize11]byte
			ringCompressAndEncode11AVX2(got[:], &f)
			ringCompressAndEncode11Generic(want[:], &f)

			if got != want {
				for i := range got {
					if got[i] != want[i] {
						t.Fatalf("pattern=%s byte=%d: mismatch got=%02x want=%02x", tc.name, i, got[i], want[i])
					}
				}
			}
		})
	}
}

// Adapted from mlkem/field_amd64_test.go (TestRingCompressAndEncode11AVX2MatchesGenericExhaustiveSingleValue).
func TestRingCompressAndEncode11AVX2MatchesGenericExhaustiveSingleValue(t *testing.T) {
	requireAVX2(t)

	for x := 0; x < int(q); x++ {
		var f ringElement
		for i := range f {
			f[i] = fieldElement(x)
		}

		var got [encodingSize11]byte
		var want [encodingSize11]byte
		ringCompressAndEncode11AVX2(got[:], &f)
		ringCompressAndEncode11Generic(want[:], &f)

		if got != want {
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("x=%d byte=%d: mismatch got=%02x want=%02x", x, i, got[i], want[i])
				}
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkRingCompressAndEncode11, AVX2).
func BenchmarkRingCompressAndEncode11AVX2(b *testing.B) {
	requireAVX2(b)

	f := randomRingElement()
	var out [encodingSize11]byte
	b.ReportAllocs()
	b.SetBytes(encodingSize11)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ringCompressAndEncode11AVX2(out[:], &f)
	}
	benchEncodeSink = out[0]
}
