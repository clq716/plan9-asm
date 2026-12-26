package gcm

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"runtime"
	"testing"
	"unsafe"
)

var sbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76, 0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0, 0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15, 0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75, 0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84, 0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf, 0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8, 0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2, 0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73, 0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb, 0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79, 0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08, 0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a, 0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e, 0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf, 0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

func gfMul(a, b byte) byte {
	var p byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1b
		}
		b >>= 1
	}
	return p
}

func subWord(w uint32) uint32 {
	return uint32(sbox[byte(w>>24)])<<24 | uint32(sbox[byte(w>>16)])<<16 | uint32(sbox[byte(w>>8)])<<8 | uint32(sbox[byte(w)])
}

func rotWord(w uint32) uint32 { return w<<8 | w>>24 }

func invMixColumns(st *[16]byte) {
	for c := 0; c < 4; c++ {
		a0, a1, a2, a3 := st[4*c], st[4*c+1], st[4*c+2], st[4*c+3]
		st[4*c] = gfMul(a0, 0x0e) ^ gfMul(a1, 0x0b) ^ gfMul(a2, 0x0d) ^ gfMul(a3, 0x09)
		st[4*c+1] = gfMul(a0, 0x09) ^ gfMul(a1, 0x0e) ^ gfMul(a2, 0x0b) ^ gfMul(a3, 0x0d)
		st[4*c+2] = gfMul(a0, 0x0d) ^ gfMul(a1, 0x09) ^ gfMul(a2, 0x0e) ^ gfMul(a3, 0x0b)
		st[4*c+3] = gfMul(a0, 0x0b) ^ gfMul(a1, 0x0d) ^ gfMul(a2, 0x09) ^ gfMul(a3, 0x0e)
	}
}

// modelKeyBytes is an independent FIPS-197 key expansion model. enc is the
// forward round-key byte stream; dec is the reverse round-key stream with
// InvMixColumns applied to the middle round keys (the layout AESDEC consumes
// and upstream expandKeyAsm produces in dec).
func modelKeyBytes(key []byte) (enc, dec []byte, nr int) {
	nk := len(key) / 4
	nr = nk + 6
	words := make([]uint32, 4*(nr+1))
	for i := 0; i < nk; i++ {
		words[i] = uint32(key[4*i])<<24 | uint32(key[4*i+1])<<16 | uint32(key[4*i+2])<<8 | uint32(key[4*i+3])
	}
	rcon := byte(1)
	for i := nk; i < len(words); i++ {
		t := words[i-1]
		if i%nk == 0 {
			t = subWord(rotWord(t)) ^ uint32(rcon)<<24
			rcon = gfMul(rcon, 2)
		} else if nk > 6 && i%nk == 4 {
			t = subWord(t)
		}
		words[i] = words[i-nk] ^ t
	}
	enc = make([]byte, 16*(nr+1))
	for i, w := range words {
		enc[4*i] = byte(w >> 24)
		enc[4*i+1] = byte(w >> 16)
		enc[4*i+2] = byte(w >> 8)
		enc[4*i+3] = byte(w)
	}
	dec = make([]byte, 16*(nr+1))
	for r := 0; r <= nr; r++ {
		blk := enc[r*16 : (r+1)*16]
		dst := dec[(nr-r)*16 : (nr-r+1)*16]
		copy(dst, blk)
		if r > 0 && r < nr {
			var tmp [16]byte
			copy(tmp[:], dst)
			invMixColumns(&tmp)
			copy(dst, tmp[:])
		}
	}
	return enc, dec, nr
}

func asmKeySchedules(tb testing.TB, key []byte) (enc, dec []uint32, nr int) {
	tb.Helper()
	n := len(key) + 28
	nr = len(key)/4 + 6
	enc = make([]uint32, n)
	dec = make([]uint32, n)
	expandKeyAsm(nr, &key[0], &enc[0], &dec[0])
	wantEnc, wantDec, wantNr := modelKeyBytes(key)
	if nr != wantNr {
		tb.Fatalf("nr %d want %d", nr, wantNr)
	}
	encBytes := unsafe.Slice((*byte)(unsafe.Pointer(&enc[0])), len(enc)*4)
	decBytes := unsafe.Slice((*byte)(unsafe.Pointer(&dec[0])), len(dec)*4)
	if !bytes.Equal(encBytes, wantEnc) {
		tb.Fatalf("expandKeyAsm enc layout mismatch key=%x got=%x want=%x", key, encBytes, wantEnc)
	}
	if !bytes.Equal(decBytes, wantDec) {
		tb.Fatalf("expandKeyAsm dec layout mismatch key=%x got=%x want=%x", key, decBytes, wantDec)
	}
	return enc, dec, nr
}

func asmEncOnly(tb testing.TB, key []byte) (enc []uint32, nr int) {
	tb.Helper()
	n := len(key) + 28
	nr = len(key)/4 + 6
	enc = make([]uint32, n)
	tmp := make([]uint32, n)
	expandKeyAsm(nr, &key[0], &enc[0], &tmp[0])
	return enc, nr
}

func decodeHex(tb testing.TB, s string) []byte {
	tb.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		tb.Fatalf("bad hex %q: %v", s, err)
	}
	return b
}

func randKey(state *uint64, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		*state = *state*6364136223846793005 + 1442695040888963407
		b[i] = byte(*state >> 33)
	}
	return b
}

// ---- independent GCM / GF(2^128) oracle ----

// gfElem stores a GF(2^128) element with the NIST/stdlib convention:
// lo = first 8 bytes big-endian (coefficient of x^0 is bit 63), hi = last 8 bytes.
type gfElem struct{ lo, hi uint64 }

func gfAdd(x, y gfElem) gfElem { return gfElem{x.lo ^ y.lo, x.hi ^ y.hi} }

func gfDouble(x gfElem) gfElem {
	msb := x.hi & 1
	d := gfElem{lo: x.lo >> 1, hi: x.hi>>1 | x.lo<<63}
	if msb != 0 {
		d.lo ^= 0xe100000000000000
	}
	return d
}

func gf128Mul(x, y gfElem) gfElem {
	var z gfElem
	for i := 0; i < 128; i++ {
		var bit uint64
		if i < 64 {
			bit = (y.lo >> uint(63-i)) & 1
		} else {
			bit = (y.hi >> uint(127-i)) & 1
		}
		if bit != 0 {
			z = gfAdd(z, x)
		}
		x = gfDouble(x)
	}
	return z
}

func gfBytes(x gfElem) [16]byte {
	var b [16]byte
	for i := 0; i < 8; i++ {
		b[i] = byte(x.lo >> uint(56-8*i))
		b[8+i] = byte(x.hi >> uint(56-8*i))
	}
	return b
}

func gfFromBytes(b []byte) gfElem {
	var x gfElem
	for i := 0; i < 8; i++ {
		x.lo = x.lo<<8 | uint64(b[i])
		x.hi = x.hi<<8 | uint64(b[8+i])
	}
	return x
}

// refGHASH computes GHASH_H over data chunks (each chunk zero-padded to 16 bytes).
func refGHASH(h [16]byte, chunks ...[]byte) [16]byte {
	hv := gfFromBytes(h[:])
	var y gfElem
	for _, d := range chunks {
		for off := 0; off < len(d); off += 16 {
			var blk [16]byte
			copy(blk[:], d[off:])
			y = gf128Mul(gfAdd(y, gfFromBytes(blk[:])), hv)
		}
	}
	return gfBytes(y)
}

var sinkBlock byte

func refGHASHAuto(h [16]byte, data []byte) [16]byte {
	if len(data) == 0 {
		return [16]byte{}
	}
	return refGHASH(h, data)
}

func newGCMState(tb testing.TB, key []byte) *gcmState {
	tb.Helper()
	ks, nr := asmEncOnly(tb, key)
	st := &gcmState{ks: ks, nr: nr}
	gcmAesInit(&st.table, ks)
	return st
}

type gcmState struct {
	ks    []uint32
	table [256]byte
	nr    int
}

// seal mirrors the same-version upstream Seal flow (aes_gcm.go / gcm_asm.go)
// using the assembly helpers: gcmAesInit (in newGCMState), gcmAesData,
// gcmAesEnc and gcmAesFinish.
func (g *gcmState) seal(nonce, plaintext, aad []byte) (ct, tag []byte) {
	var counter, tagMask [16]byte
	if len(nonce) == 12 {
		copy(counter[:], nonce)
		counter[15] = 1
	} else {
		gcmAesData(&g.table, nonce, &counter)
		gcmAesFinish(&g.table, &tagMask, &counter, uint64(len(nonce)), 0)
	}
	encryptBlockAsm(g.nr, &g.ks[0], &tagMask[0], &counter[0])
	var tagOut [16]byte
	gcmAesData(&g.table, aad, &tagOut)
	out := make([]byte, len(plaintext))
	if len(plaintext) > 0 {
		gcmAesEnc(&g.table, out, plaintext, &counter, &tagOut, g.ks)
	}
	gcmAesFinish(&g.table, &tagMask, &tagOut, uint64(len(plaintext)), uint64(len(aad)))
	return out, append([]byte(nil), tagOut[:]...)
}

// open mirrors the same-version upstream Open flow.
func (g *gcmState) open(nonce, ct, tag, aad []byte) ([]byte, bool) {
	var counter, tagMask [16]byte
	if len(nonce) == 12 {
		copy(counter[:], nonce)
		counter[15] = 1
	} else {
		gcmAesData(&g.table, nonce, &counter)
		gcmAesFinish(&g.table, &tagMask, &counter, uint64(len(nonce)), 0)
	}
	encryptBlockAsm(g.nr, &g.ks[0], &tagMask[0], &counter[0])
	var expectedTag [16]byte
	gcmAesData(&g.table, aad, &expectedTag)
	out := make([]byte, len(ct))
	if len(ct) > 0 {
		gcmAesDec(&g.table, out, ct, &counter, &expectedTag, g.ks)
	}
	gcmAesFinish(&g.table, &tagMask, &expectedTag, uint64(len(ct)), uint64(len(aad)))
	if len(tag) != 16 {
		return nil, false
	}
	diff := byte(0)
	for i := 0; i < 16; i++ {
		diff |= expectedTag[i] ^ tag[i]
	}
	if diff != 0 {
		return nil, false
	}
	return out, true
}

func mustCipher(tb testing.TB, key []byte) interface {
	Encrypt(dst, src []byte)
	Decrypt(dst, src []byte)
} {
	tb.Helper()
	blk, err := aes.NewCipher(key)
	if err != nil {
		tb.Fatal(err)
	}
	return blk
}

func hFor(tb testing.TB, key []byte) [16]byte {
	tb.Helper()
	blk, err := aes.NewCipher(key)
	if err != nil {
		tb.Fatal(err)
	}
	var h, zero [16]byte
	blk.Encrypt(h[:], zero[:])
	return h
}

func sealStd(tb testing.TB, key, nonce, pt, aad []byte) (ct, tag []byte) {
	tb.Helper()
	blk, err := aes.NewCipher(key)
	if err != nil {
		tb.Fatal(err)
	}
	aead, err := cipher.NewGCMWithNonceSize(blk, len(nonce))
	if err != nil {
		tb.Fatal(err)
	}
	out := aead.Seal(nil, nonce, pt, aad)
	return out[:len(pt)], out[len(pt):]
}

func randBytesN(state *uint64, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		*state = *state*6364136223846793005 + 1442695040888963407
		b[i] = byte(*state >> 33)
	}
	return b
}

func TestGcmAesData(t *testing.T) {
	// Direct gcmAesData contract: table produced by same-version gcmAesInit from
	// a same-version expandKeyAsm key schedule; result T = GHASH_H(data) with
	// zero initial accumulator (the input contents of T are overwritten).
	state := uint64(0x3141592653589793)
	var keys [][]byte
	keys = append(keys, bytes.Repeat([]byte{0}, 16))
	keys = append(keys, randKey(&state, 16), randKey(&state, 24), randKey(&state, 32))
	dataLens := []int{0, 1, 13, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 200}
	for ki, key := range keys {
		st := newGCMState(t, key)
		h := hFor(t, key)
		// table must be a non-trivial legal state (some zero slots exist; verify not all zero)
		var allZero = true
		for _, b := range st.table {
			if b != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			t.Fatalf("key %d: gcmAesInit produced an all-zero table", ki)
		}
		for _, l := range dataLens {
			data := randBytesN(&state, l)
			// Sentinel initial T: gcmAesData overwrites it rather than XOR-accumulating.
			T := [16]byte{}
			for i := range T {
				T[i] = byte(0xa0 + i)
			}
			gcmAesData(&st.table, data, &T)
			// gcmAesData returns the architecture's internal GHASH accumulator
			// (the representation consumed by same-arch gcmAesFinish):
			//   amd64: byte-reversed NIST GHASH (PCLMUL little-endian internal view)
			//   arm64: VREV64 of NIST GHASH (bytes reversed within each 64-bit lane)
			// Only the same-arch finish flow turns this into the standard final tag,
			// which is checked against crypto/cipher below and in the finish tests.
			want := refGHASH(h, data)
			if runtime.GOARCH == "amd64" {
				for i := 0; i < 8; i++ {
					want[i], want[15-i] = want[15-i], want[i]
				}
			} else if runtime.GOARCH == "arm64" {
				for i := 0; i < 4; i++ {
					want[i], want[7-i] = want[7-i], want[i]
					want[8+i], want[15-i] = want[15-i], want[8+i]
				}
			} else {
				t.Fatalf("unsupported arch %s", runtime.GOARCH)
			}
			if T != want {
				t.Fatalf("key %d len %d: gcmAesData got %x want GHASH %x", ki, l, T, want)
			}
			var T2 [16]byte
			gcmAesData(&st.table, data, &T2)
			if T2 != want {
				t.Fatalf("key %d len %d: zero-init gcmAesData got %x want %x", ki, l, T2, want)
			}
		}
	}

	// Same-version complete upstream flow (init + data + enc + finish) against
	// the independent crypto/cipher public GCM interface and NIST vectors.
	nist := []struct {
		name, key, nonce, pt, aad, ct, tag string
	}{
		{"TC1", "00000000000000000000000000000000", "000000000000000000000000", "", "", "", "58e2fccefa7e3061367f1d57a4e7455a"},
		{"TC2", "00000000000000000000000000000000", "000000000000000000000000", "00000000000000000000000000000000", "", "0388dace60b6a392f328c2b971b2fe78", "ab6e47d42cec13bdf53a67b21257bddf"},
		{"TC3", "feffe9928665731c6d6a8f9467308308", "cafebabefacedbaddecaf888", "d9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a721c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b391aafd255", "", "42831ec2217774244b7221b784d0d49ce3aa212f2c02a4e035c17e2329aca12e21d514b25466931c7d8f6a5aac84aa051ba30b396a0aac973d58e091473f5985", "4d5c2af327cd64a62cf35abd2ba6fab4"},
		{"TC4", "feffe9928665731c6d6a8f9467308308", "cafebabefacedbaddecaf888", "d9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a721c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b39", "feedfacedeadbeeffeedfacedeadbeefabaddad2", "42831ec2217774244b7221b784d0d49ce3aa212f2c02a4e035c17e2329aca12e21d514b25466931c7d8f6a5aac84aa051ba30b396a0aac973d58e091", "5bc94fbc3221a5db94fae95ae7121a47"},
		{"TC13", "0000000000000000000000000000000000000000000000000000000000000000", "000000000000000000000000", "", "", "", "530f8afbc74536b9a963b4f1c4cb738b"},
		{"TC14", "0000000000000000000000000000000000000000000000000000000000000000", "000000000000000000000000", "00000000000000000000000000000000", "", "cea7403d4d606b6e074ec5d3baf39d18", "d0d1c8a799996bf0265b98b5d48ab919"},
	}
	for _, v := range nist {
		key := decodeHex(t, v.key)
		nonce := decodeHex(t, v.nonce)
		pt := decodeHex(t, v.pt)
		aad := decodeHex(t, v.aad)
		wantCt := decodeHex(t, v.ct)
		wantTag := decodeHex(t, v.tag)
		st := newGCMState(t, key)
		gotCt, gotTag := st.seal(nonce, pt, aad)
		if !bytes.Equal(gotCt, wantCt) || !bytes.Equal(gotTag, wantTag) {
			t.Fatalf("%s: got ct=%x tag=%x want ct=%x tag=%x", v.name, gotCt, gotTag, wantCt, wantTag)
		}
		// stdlib public API agrees with the NIST vector.
		stdCt, stdTag := sealStd(t, key, nonce, pt, aad)
		if !bytes.Equal(stdCt, wantCt) || !bytes.Equal(stdTag, wantTag) {
			t.Fatalf("%s: stdlib disagrees with NIST vector: ct=%x tag=%x", v.name, stdCt, stdTag)
		}
	}

	// Randomized public-interface comparison over key/nonce/plaintext/AAD sizes,
	// including the non-12-byte nonce branch (which calls gcmAesData on the nonce
	// and gcmAesFinish with pLen=len(nonce), dLen=0).
	for _, keyLen := range []int{16, 24, 32} {
		for _, nonceLen := range []int{12, 8, 13, 16, 17, 32} {
			key := randKey(&state, keyLen)
			nonce := randBytesN(&state, nonceLen)
			st := newGCMState(t, key)
			for _, ptLen := range []int{0, 1, 15, 16, 17, 31, 32, 33, 64, 65, 127, 128, 129} {
				pt := randBytesN(&state, ptLen)
				for _, aadLen := range []int{0, 1, 13, 16, 17, 40, 128, 129} {
					aad := randBytesN(&state, aadLen)
					gotCt, gotTag := st.seal(nonce, pt, aad)
					wantCt, wantTag := sealStd(t, key, nonce, pt, aad)
					if !bytes.Equal(gotCt, wantCt) || !bytes.Equal(gotTag, wantTag) {
						t.Fatalf("key=%d nonce=%d pt=%d aad=%d: seal mismatch ct=%x/%x tag=%x/%x", keyLen, nonceLen, ptLen, aadLen, gotCt, wantCt, gotTag, wantTag)
					}
					// Open ours with stdlib public interface.
					blk, _ := aes.NewCipher(key)
					aead, err := cipher.NewGCMWithNonceSize(blk, nonceLen)
					if err != nil {
						t.Fatal(err)
					}
					plain, err := aead.Open(nil, nonce, append(append([]byte(nil), gotCt...), gotTag...), aad)
					if err != nil || !bytes.Equal(plain, pt) {
						t.Fatalf("stdlib Open failed: key=%d nonce=%d pt=%d aad=%d err=%v", keyLen, nonceLen, ptLen, aadLen, err)
					}
					// Open stdlib output with the assembly flow (gcmAesDec + finish).
					back, ok := st.open(nonce, wantCt, wantTag, aad)
					if !ok || !bytes.Equal(back, pt) {
						t.Fatalf("asm Open failed: key=%d nonce=%d pt=%d aad=%d ok=%v", keyLen, nonceLen, ptLen, aadLen, ok)
					}
					badTag := append([]byte(nil), gotTag...)
					badTag[0] ^= 1
					if _, ok := st.open(nonce, gotCt, badTag, aad); ok {
						t.Fatalf("asm Open accepted a corrupted tag")
					}
				}
			}
		}
	}
}

func BenchmarkGcmAesData(b *testing.B) {
	key := make([]byte, 16)
	st := newGCMState(b, key)
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i)
	}
	var T [16]byte
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gcmAesData(&st.table, data, &T)
	}
	sinkBlock = T[0]
}
