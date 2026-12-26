package cipher

// An independent reference for the GCM functions of this package: AES with arbitrary
// round keys (AESE/AESMC semantics), the official GHASH arithmetic operation by
// operation, and the table that gcmAesInit builds.

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"testing"
)

var sbox = func() (s [256]byte) {
	p, q := byte(1), byte(1)
	for {
		p = p ^ p<<1 ^ (p>>7)*0x1b
		q ^= q << 1
		q ^= q << 2
		q ^= q << 4
		if q&0x80 != 0 {
			q ^= 0x09
		}
		s[p] = q ^ (q<<1 | q>>7) ^ (q<<2 | q>>6) ^ (q<<3 | q>>5) ^ (q<<4 | q>>4) ^ 0x63
		if p == 1 {
			break
		}
	}
	s[0] = 0x63
	return
}()

func xtime(a byte) byte { return a<<1 ^ (a>>7)*0x1b }

// aesBlock encrypts b with the round keys rk (16*(nr+1) bytes) like the assembly:
// AESE+AESMC for all rounds but the last, AESE, then XOR with the last key.
func aesBlock(rk []byte, b [16]byte) [16]byte {
	nr := len(rk)/16 - 1
	for r := 0; r < nr; r++ {
		var t [16]byte
		for i := range b {
			b[i] ^= rk[16*r+i]
		}
		for i := range t { // ShiftRows, SubBytes
			t[i] = sbox[b[(i+4*(i%4))%16]]
		}
		b = t
		if r < nr-1 { // MixColumns
			for c := 0; c < 16; c += 4 {
				a0, a1, a2, a3 := b[c], b[c+1], b[c+2], b[c+3]
				x := a0 ^ a1 ^ a2 ^ a3
				b[c] ^= x ^ xtime(a0^a1)
				b[c+1] ^= x ^ xtime(a1^a2)
				b[c+2] ^= x ^ xtime(a2^a3)
				b[c+3] ^= x ^ xtime(a3^a0)
			}
		}
	}
	for i := range b {
		b[i] ^= rk[16*nr+i]
	}
	return b
}

func keyBytes(ks []uint32) []byte {
	b := make([]byte, 4*len(ks))
	for i, w := range ks {
		binary.LittleEndian.PutUint32(b[4*i:], w)
	}
	return b
}

// expand is the FIPS-197 key expansion, round keys as bytes.
func expand(key []byte) []byte {
	nk := len(key) / 4
	w := make([]byte, 16*(nk+7))
	copy(w, key)
	rcon := byte(1)
	for i := nk; i < len(w)/4; i++ {
		t := [4]byte(w[4*i-4 : 4*i])
		if i%nk == 0 {
			t = [4]byte{sbox[t[1]] ^ rcon, sbox[t[2]], sbox[t[3]], sbox[t[0]]}
			rcon = xtime(rcon)
		} else if nk == 8 && i%nk == 4 {
			t = [4]byte{sbox[t[0]], sbox[t[1]], sbox[t[2]], sbox[t[3]]}
		}
		for j := 0; j < 4; j++ {
			w[4*i+j] = w[4*i-4*nk+j] ^ t[j]
		}
	}
	return w
}

type lanes [2]uint64

func clmul(a, b uint64) (r lanes) {
	for i := uint(0); i < 64; i++ {
		if b>>i&1 == 1 {
			r[0] ^= a << i
			if i > 0 {
				r[1] ^= a >> (64 - i)
			}
		}
	}
	return
}

func xor(a, b lanes) lanes { return lanes{a[0] ^ b[0], a[1] ^ b[1]} }
func swap(a lanes) lanes   { return lanes{a[1], a[0]} }
func ld(b []byte) lanes {
	return lanes{binary.LittleEndian.Uint64(b), binary.LittleEndian.Uint64(b[8:])}
}
func st(b []byte, v lanes) {
	binary.LittleEndian.PutUint64(b, v[0])
	binary.LittleEndian.PutUint64(b[8:], v[1])
}

const polyC = 0xC200000000000000

// reduce is the reduction of the official code, step by step.
func reduce(acc0, acc1, accm lanes) lanes {
	m := xor(xor(accm, acc0), acc1)
	acc0[1] ^= m[0]
	acc1[0] ^= m[1]
	acc0 = xor(swap(acc0), clmul(polyC, acc0[0]))
	acc1 = xor(acc1, clmul(polyC, acc0[0]))
	return xor(acc0, swap(acc1))
}

// mulH multiplies the accumulator x by the table entry (h, k) as one block of the official code.
func mulH(x, h, k lanes) lanes {
	return reduce(clmul(x[1], h[1]), clmul(x[0], h[0]), clmul(x[0]^x[1], k[0]))
}

// makeTable is what gcmAesInit stores for the hash key h = AES_K(0).
func makeTable(h [16]byte) (t [256]byte) {
	b0 := lanes{binary.BigEndian.Uint64(h[:]), binary.BigEndian.Uint64(h[8:])}
	mask := -(b0[0] >> 63)
	b0 = lanes{b0[0]<<1 ^ b0[1]>>63 ^ mask&polyC, b0[1]<<1 ^ mask&1}
	k := lanes{b0[0] ^ b0[1], b0[0] ^ b0[1]}
	st(t[224:], b0)
	st(t[240:], k)
	p := b0
	for off := 192; off >= 0; off -= 32 {
		p = mulH(p, b0, k)
		st(t[off:], p)
		st(t[off+16:], lanes{p[0] ^ p[1], p[0] ^ p[1]})
	}
	return
}

// ghash folds the blocks of c (zero-padded) into the accumulator T (internal form).
func ghash(tbl *[256]byte, T []byte, c []byte) {
	x := ld(T)
	h, k := ld(tbl[224:]), ld(tbl[240:])
	for len(c) > 0 {
		var b [16]byte
		c = c[copy(b[:], c):]
		x = mulH(xor(x, lanes{binary.BigEndian.Uint64(b[:]), binary.BigEndian.Uint64(b[8:])}), h, k)
	}
	st(T, x)
}

// refCrypt is gcmAesEnc (dec false) or gcmAesDec (dec true); dst may be src.
func refCrypt(tbl *[256]byte, dst, src []byte, ctr, T *[16]byte, ks []uint32, dec bool) {
	rk := keyBytes(ks)
	n := binary.BigEndian.Uint32(ctr[12:])
	c := make([]byte, len(src))
	for i := 0; i < len(src); i += 16 {
		n++
		var cb [16]byte
		copy(cb[:], ctr[:12])
		binary.BigEndian.PutUint32(cb[12:], n)
		k := aesBlock(rk, cb)
		for j := i; j < len(src) && j < i+16; j++ {
			s := src[j]
			dst[j] = s ^ k[j-i]
			if dec {
				c[j] = s
			} else {
				c[j] = dst[j]
			}
		}
	}
	ghash(tbl, T[:], c)
}

// TestReference checks the reference itself against crypto/aes and crypto/cipher.
func TestReference(t *testing.T) {
	rng := newRand(99)
	for _, kl := range []int{16, 24, 32} {
		key := make([]byte, kl)
		fill8(rng, key)
		rk := expand(key)
		blk, _ := aes.NewCipher(key)
		var in [16]byte
		fill8(rng, in[:])
		var want [16]byte
		blk.Encrypt(want[:], in[:])
		if got := aesBlock(rk, in); got != want {
			t.Fatalf("aes-%d: %x want %x", 8*kl, got, want)
		}
		// GCM: tag = rev(GHASH(C || lengths)) ^ E(J0), counter J0 = nonce||1
		aead, _ := cipher.NewGCM(blk)
		nonce := make([]byte, 12)
		fill8(rng, nonce)
		pt := make([]byte, 77)
		fill8(rng, pt)
		sealed := aead.Seal(nil, nonce, pt, nil)
		var h [16]byte
		blk.Encrypt(h[:], h[:])
		tbl := makeTable(h)
		var ctr, T [16]byte
		copy(ctr[:], nonce)
		ctr[15] = 1
		ks := make([]uint32, len(rk)/4)
		for i := range ks {
			ks[i] = binary.LittleEndian.Uint32(rk[4*i:])
		}
		ct := make([]byte, len(pt))
		refCrypt(&tbl, ct, pt, &ctr, &T, ks, false)
		var lens [16]byte
		binary.BigEndian.PutUint64(lens[8:], uint64(8*len(pt)))
		ghash(&tbl, T[:], lens[:])
		var tag [16]byte
		binary.BigEndian.PutUint64(tag[:], binary.LittleEndian.Uint64(T[:]))
		binary.BigEndian.PutUint64(tag[8:], binary.LittleEndian.Uint64(T[8:]))
		mask := aesBlock(rk, ctr)
		for i := range tag {
			tag[i] ^= mask[i]
		}
		if string(ct) != string(sealed[:len(pt)]) || string(tag[:]) != string(sealed[len(pt):]) {
			t.Fatalf("gcm-%d: reference differs from crypto/cipher", 8*kl)
		}
		// decryption gives the same tag
		var T2 [16]byte
		pt2 := make([]byte, len(ct))
		refCrypt(&tbl, pt2, ct, &ctr, &T2, ks, true)
		ghash(&tbl, T2[:], lens[:])
		if string(pt2) != string(pt) || T2 != T {
			t.Fatalf("gcm-%d: reference decryption", 8*kl)
		}
	}
}
