// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// SHA256 hash algorithm. See FIPS 180-2.

// Adapted from cloudflare/go/src/src/cmd/internal/notsha256/sha256_test.go for the isolated assembly entry.
package notsha256

import (
	"math/rand"
	"testing"
)

// Compare complete digest state with the upstream Go implementation.
func TestBlockGeneric(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, count := range []int{1, 2, 3, 20} {
		var gen, asm digest
		gen.Reset()
		asm.Reset()
		buf := make([]byte, BlockSize*count)
		rng.Read(buf)
		blockGeneric(&gen, buf)
		block(&asm, buf)
		if gen != asm {
			t.Errorf("%d blocks, got %#v, want %#v", count, asm, gen)
		}
	}
}

func BenchmarkBlock(b *testing.B) {
	var d digest
	d.Reset()
	buf := make([]byte, BlockSize*20)
	rand.New(rand.NewSource(1)).Read(buf)
	b.SetBytes(int64(len(buf)))
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		block(&d, buf)
	}
}
