// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package xts

import (
	"testing"
)

const GF128_FDBK = 0x87

func diffRefMul2(tweak *[blockSize]byte, isGB bool) {
	var carry byte
	if !isGB {
		for i := range tweak {
			carryOut := tweak[i] >> 7
			tweak[i] = tweak[i]<<1 | carry
			carry = carryOut
		}
		if carry != 0 {
			tweak[0] ^= GF128_FDBK
		}
	} else {
		for i := range tweak {
			carryOut := (tweak[i] << 7) & 0x80
			tweak[i] = tweak[i]>>1 | carry
			carry = carryOut
		}
		if carry != 0 {
			tweak[0] ^= 0xe1
		}
	}
}

func TestDoubleTweaks(t *testing.T) {

	requireCPU(t)
	for _, gb := range []bool{false, true} {
		for seed := 0; seed < 256; seed++ {
			var got [blockSize]byte
			for j := range got {
				got[j] = byte(seed + 37*j)
			}
			want := got

			for _, size := range []int{1, 2, 4, 8, 16} {
				out := make([]byte, size*blockSize)
				doubleTweaks(&got, out, gb)
				for j := 0; j < size; j++ {
					if [blockSize]byte(out[j*blockSize:]) != want {
						t.Fatalf("gb=%t, block %d", gb, j)
					}
					diffRefMul2(&want, gb)
				}
			}

			if got != want {
				t.Fatalf("gb=%t seed=%d: got %x want %x", gb, seed, got, want)
			}
		}
	}
}

func BenchmarkDoubleTweaks(b *testing.B) {
	requireCPU(b)
	x := [blockSize]byte{1, 2, 3, 4}
	var out [128]byte
	b.SetBytes(128)
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		doubleTweaks(&x, out[:], false)
	}
}
