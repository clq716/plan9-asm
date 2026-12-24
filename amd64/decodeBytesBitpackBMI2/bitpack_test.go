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

func TestDecodeBytesBitpackBMI2(t *testing.T) {
	rng := rand.New(rand.NewSource(336))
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
			refEncodeBytesBitpack(buf, words, bitWidth)
			count := uint(len(words)) * 8
			dec := make([]byte, count+64)
			for i := range dec {
				dec[i] = 0xEE
			}
			decodeBytesBitpackBMI2(dec, buf, count, bitWidth)
			for i := uint(0); i < count; i++ {
				want := byte((words[i/8] >> ((i % 8) * 8)) & mask)
				if dec[i] != want {
					t.Fatalf("bitWidth=%d iter=%d: dec byte %d = %#x want %#x", bitWidth, iter, i, dec[i], want)
				}
			}
		}
	}
	// fixed vector: bitWidth=4 nibble unpack
	buf := make([]byte, 64)
	n := refEncodeBytesBitpack(buf, []uint64{0x0807060504030201}, 4)
	_ = n
	dec := make([]byte, 16)
	decodeBytesBitpackBMI2(dec, buf, 8, 4)
	for i, v := range []byte{1, 2, 3, 4, 5, 6, 7, 8} {
		if dec[i] != v {
			t.Fatalf("fixed decode: byte %d = %#x want %#x", i, dec[i], v)
		}
	}
}

func BenchmarkDecodeBytesBitpackBMI2(b *testing.B) {
	buf := make([]byte, 8*128)
	for i := range buf {
		buf[i] = byte(i)
	}
	dec := make([]byte, 8*128)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeBytesBitpackBMI2(dec, buf, 128*8, 8)
	}
}
