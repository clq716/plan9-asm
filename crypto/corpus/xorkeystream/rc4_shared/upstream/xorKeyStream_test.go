package rc4

import (
	"crypto/rc4"
	"testing"
)

func TestXorKeyStream(t *testing.T) {
	for _, n := range []int{0, 1, 16, 256, 1000} {
		key := make([]byte, 16)
		for i := range key {
			key[i] = byte(i * 13 + 1)
		}
		c, err := rc4.NewCipher(key)
		if err != nil {
			t.Fatal(err)
		}
		// reference keystream from crypto/rc4 (stdlib uses its own asm but the
		// RC4 algorithm is fully specified: identical output)
		src := make([]byte, n+1) // n=0 must not panic on &src[0]
		for i := range src {
			src[i] = byte(i * 7 % 256)
		}
		ref := make([]byte, n)
		c.XORKeyStream(ref[:n], src[:n])

		var sbox [256]uint32
		for i := 0; i < 256; i++ {
			sbox[i] = uint32(i)
		}
		// KSA replicating stdlib rc4: mix key into sbox
		var i, j uint8
		// note: the caller is expected to pass an already-KSA'd sbox; build it
		// the standard way here.
		k := 0
		for i2 := 0; i2 < 256; i2++ {
			j = uint8(int(j) + int(sbox[i2]) + int(key[k]))
			k = (k + 1) % len(key)
			sbox[i2], sbox[j] = sbox[j], sbox[i2]
		}
		dst := make([]byte, n+16)
		i, j = 0, 0
		xorKeyStream(&dst[0], &src[0], n, &sbox, &i, &j)
			for k := 0; k < n; k++ {
			if dst[k] != ref[k] {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, k, dst[k], ref[k])
			}
		}
	}
}

func BenchmarkXorKeyStream(b *testing.B) {
	var sbox [256]uint32
	for i := 0; i < 256; i++ {
		sbox[i] = uint32(i)
	}
	var i, j uint8
	src := make([]byte, 512)
	dst := make([]byte, 512)
	b.SetBytes(512)
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		xorKeyStream(&dst[0], &src[0], 512, &sbox, &i, &j)
	}
}