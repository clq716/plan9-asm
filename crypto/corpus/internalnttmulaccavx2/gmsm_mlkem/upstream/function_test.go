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

// Adapted from mlkem/field_arm64_test.go (TestNEONNTTMulAccMatchesMontgomery).
func TestAVX2NTTMulAccMatchesMontgomery(t *testing.T) {
	requireAVX2(t)
	for i := 0; i < 100; i++ {
		lhs := randomRingElement()
		rhs := randomRingElement()
		accAVX2 := randomRingElement()
		accRef := accAVX2

		internalMontNTT(&lhs)
		internalMontNTT(&rhs)
		internalMontNTT(&accAVX2)
		internalMontNTT(&accRef)

		nlhs := nttElement(lhs)
		nrhs := nttElement(rhs)
		naccAVX2 := nttElement(accAVX2)
		naccRef := nttElement(accRef)

		internalNTTMulAccAVX2(&naccAVX2, &nlhs, &nrhs)
		nttMontMulAcc(&naccRef, &nlhs, &nrhs)

		for j := range naccAVX2 {
			if naccAVX2[j] != naccRef[j] {
				t.Fatalf("iter=%d idx=%d: NTTMulAcc mismatch: got=%d want=%d", i, j, naccAVX2[j], naccRef[j])
			}
		}
	}
}

// Adapted from mlkem/field_amd64_test.go (BenchmarkNTTMulAcc, AVX2).
func BenchmarkInternalNTTMulAccAVX2(b *testing.B) {
	requireAVX2(b)

	lhs := randomRingElement()
	rhs := randomRingElement()
	acc := randomRingElement()
	internalMontNTT(&lhs)
	internalMontNTT(&rhs)
	internalMontNTT(&acc)
	nlhs := nttElement(lhs)
	nrhs := nttElement(rhs)
	nacc := nttElement(acc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		acc2 := nacc
		internalNTTMulAccAVX2(&acc2, &nlhs, &nrhs)
	}
}
