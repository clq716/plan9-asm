// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from encoder_amd64_test.go.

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

// Adapted from mldsa/encoder_amd64_test.go (TestBitUnpackSignedTwoPower17AVX2).
func TestBitUnpackSignedTwoPower17AVX2(t *testing.T) {
	requireAVX2(t)

	for i := 0; i < 16; i++ {
		r := randomRingElement()
		// encode first, then decode
		packed := bitPackSignedTwoPower17Generic_(r)

		var got ringElement
		bitUnpackSignedTwoPower17AVX2(&packed[0], &got)

		var want ringElement
		bitUnpackSignedTwoPower17Generic(packed[:], &want)

		if got != want {
			t.Fatalf("bitUnpackSignedTwoPower17AVX2 mismatch on iteration %d", i)
		}
	}
}

// Adapted from mldsa/encoder_amd64_test.go (BenchmarkBitUnpackSignedTwoPower17AVX2, AVX2).
func BenchmarkBitUnpackSignedTwoPower17AVX2(b *testing.B) {
	requireAVX2(b)
	r := randomRingElement()
	packed := bitPackSignedTwoPower17Generic_(r)
	var out ringElement

	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bitUnpackSignedTwoPower17AVX2(&packed[0], &out)
	}
	benchmarkBitUnpackSink = out
}
