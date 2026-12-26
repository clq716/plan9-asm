package rle

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// upstream rle.go encodeBytesBitpackDefault.
func refEncodeBytesBitpack(dst []byte, src []uint64, bitWidth uint) int {
	bitMask := uint64(1<<bitWidth) - 1
	n := 0
	for _, word := range src {
		word = (word & bitMask) |
			(((word >> 8) & bitMask) << (1 * bitWidth)) |
			(((word >> 16) & bitMask) << (2 * bitWidth)) |
			(((word >> 24) & bitMask) << (3 * bitWidth)) |
			(((word >> 32) & bitMask) << (4 * bitWidth)) |
			(((word >> 40) & bitMask) << (5 * bitWidth)) |
			(((word >> 48) & bitMask) << (6 * bitWidth)) |
			(((word >> 56) & bitMask) << (7 * bitWidth))
		binary.LittleEndian.PutUint64(dst[n:], word)
		n += int(bitWidth)
	}
	return n
}

func TestEncodeBytesBitpackBMI2(t *testing.T) {
	rng := rand.New(rand.NewSource(335))
	for _, bitWidth := range []uint{1, 2, 3, 4, 5, 7, 8} {
		for iter := 0; iter < 10; iter++ {
			words := make([]uint64, 8+rng.Intn(24))
			mask := uint64(1<<bitWidth) - 1
			for i := range words {
				w := uint64(0)
				for k := uint(0); k < 8; k++ {
					w |= uint64(rng.Intn(int(mask)+1)) << (8 * k)
				}
				words[i] = w
			}
			buf := make([]byte, 8*len(words)+64)
			n := encodeBytesBitpackBMI2(buf, words, bitWidth)
			wantN := int(bitWidth) * len(words)
			if n != wantN {
				t.Fatalf("bitWidth=%d iter=%d: n=%d want %d", bitWidth, iter, n, wantN)
			}
			want := make([]byte, 8*len(words)+64)
			refEncodeBytesBitpack(want, words, bitWidth)
			for i := 0; i < n; i++ {
				if buf[i] != want[i] {
					t.Fatalf("bitWidth=%d iter=%d: byte %d = %#x want %#x", bitWidth, iter, i, buf[i], want[i])
				}
			}
		}
	}
	buf := make([]byte, 64)
	n := encodeBytesBitpackBMI2(buf, []uint64{0x0807060504030201}, 4)
	if n != 4 || buf[0] != 0x21 || buf[1] != 0x43 || buf[2] != 0x65 || buf[3] != 0x87 {
		t.Fatalf("fixed: n=%d buf=% x", n, buf[:8])
	}
}

func BenchmarkEncodeBytesBitpackBMI2(b *testing.B) {
	words := make([]uint64, 128)
	for i := range words {
		words[i] = 0x03020100ffffff01
	}
	dst := make([]byte, 8*len(words)+64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeBytesBitpackBMI2(dst, words, 8)
	}
}
