// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from BytomDAO/bytom/src/lib/golang.org/x/crypto/sha3/sha3_test.go for the isolated assembly entry.
package sha3

import "testing"

func TestPermutationFunction(t *testing.T) {
	var zero, pattern [25]uint64
	for i := range pattern {
		pattern[i] = uint64(i + 1)
	}
	for i, initial := range [][25]uint64{zero, pattern} {
		got, want := initial, initial
		referenceKeccakF1600(&want)
		keccakF1600(&got)
		if got != want {
			t.Errorf("case %d, got %#x, want %#x", i, got, want)
		}
	}
}

func BenchmarkPermutationFunction(b *testing.B) {
	b.SetBytes(int64(200))
	var lanes [25]uint64
	for i := 0; i < b.N; i++ {
		keccakF1600(&lanes)
	}
}
