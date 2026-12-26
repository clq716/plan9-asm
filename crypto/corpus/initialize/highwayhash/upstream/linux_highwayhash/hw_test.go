package highwayhash

// Shared model helpers replicated from initialize*/updateSSE4_amd64.s DATA
// blocks (upstream minio/highwayhash).

import (
	"encoding/binary"
	"testing"
)

var asmCons = [8]uint64{
	0xdbe6d5d5fe4cce2f, 0xa4093822299f31d0, 0x13198a2e03707344, 0x243f6a8885a308d3,
	0x3bd39e10cb0ef593, 0xc0acf169b5f18a8c, 0xbe5466cf34e90c6c, 0x452821e638d01377,
}

func expectedInit(key []byte) [16]uint64 {
	var k, c [32]uint32
	for i := 0; i < 8; i++ {
		k[i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	for i := 0; i < 16; i++ {
		c[i] = uint32(asmCons[i/2] >> uint(32*(i%2)))
	}
	rev := func(v []uint32) []uint32 { return []uint32{v[1], v[0], v[3], v[2]} }
	lo := rev(k[0:4])
	hi := rev(k[4:8])
	var d [32]uint32
	for j := 0; j < 4; j++ {
		d[j] = k[j] ^ c[j]
		d[4+j] = k[4+j] ^ c[4+j]
		d[8+j] = lo[j] ^ c[8+j]
		d[12+j] = hi[j] ^ c[12+j]
		d[16+j] = c[j]
		d[20+j] = c[4+j]
		d[24+j] = c[8+j]
		d[28+j] = c[12+j]
	}
	var s [16]uint64
	for i := 0; i < 16; i++ {
		s[i] = uint64(d[2*i]) | uint64(d[2*i+1])<<32
	}
	return s
}

func testKey() []byte {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i * 11 + 3)
	}
	return key
}

var shuffleMask = [16]byte{3, 12, 2, 5, 14, 1, 15, 0, 11, 4, 10, 13, 9, 6, 8, 7}

func zipperMerge16(v *[16]byte) [16]byte {
	var o [16]byte
	for i, m := range shuffleMask {
		o[i] = v[m]
	}
	return o
}

func lo32(x uint64) uint64 { return x & 0xffffffff }

type lane struct{ lo, hi uint64 }

func (l *lane) loadWords(w []uint64) {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[0:8], w[0])
	binary.LittleEndian.PutUint64(b[8:16], w[1])
	l.load16(b[:])
}

func (l *lane) load16(b []byte) {
	l.lo = binary.LittleEndian.Uint64(b[0:8])
	l.hi = binary.LittleEndian.Uint64(b[8:16])
}

func (l *lane) merge() [16]byte {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[0:8], l.lo)
	binary.LittleEndian.PutUint64(b[8:16], l.hi)
	return zipperMerge16(&b)
}

func refUpdate(st *[16]uint64, msg []byte) [16]uint64 {
	var v00, v01, v10, v11, m00, m01, m10, m11 lane
	v00.loadWords(st[0:2]); v01.loadWords(st[2:4])
	v10.loadWords(st[4:6]); v11.loadWords(st[6:8])
	m00.loadWords(st[8:10]); m01.loadWords(st[10:12])
	m10.loadWords(st[12:14]); m11.loadWords(st[14:16])
	for off := 0; off+32 <= len(msg); off += 32 {
		var msg0, msg1, t lane
		msg0.load16(msg[off : off+16])
		msg1.load16(msg[off+16 : off+32])
		v10.lo += msg0.lo + m00.lo; v10.hi += msg0.hi + m00.hi
		v11.lo += msg1.lo + m01.lo; v11.hi += msg1.hi + m01.hi
		m00.lo ^= lo32(v10.lo) * (v00.lo >> 32); m00.hi ^= lo32(v10.hi) * (v00.hi >> 32)
		m01.lo ^= lo32(v11.lo) * (v01.lo >> 32); m01.hi ^= lo32(v11.hi) * (v01.hi >> 32)
		v00.lo += m10.lo; v00.hi += m10.hi
		v01.lo += m11.lo; v01.hi += m11.hi
		m10.lo ^= lo32(v00.lo) * (v10.lo >> 32); m10.hi ^= lo32(v00.hi) * (v10.hi >> 32)
		m11.lo ^= lo32(v01.lo) * (v11.lo >> 32); m11.hi ^= lo32(v01.hi) * (v11.hi >> 32)
		z0 := v10.merge(); z1 := v11.merge()
		t.load16(z0[:]); v00.lo += t.lo; v00.hi += t.hi
		t.load16(z1[:]); v01.lo += t.lo; v01.hi += t.hi
		z0 = v00.merge(); z1 = v01.merge()
		t.load16(z0[:]); v10.lo += t.lo; v10.hi += t.hi
		t.load16(z1[:]); v11.lo += t.lo; v11.hi += t.hi
	}
	var out, b [16]byte
	pack := func(l lane, i int) {
		var t [16]byte
		binary.LittleEndian.PutUint64(t[0:8], l.lo)
		binary.LittleEndian.PutUint64(t[8:16], l.hi)
		copy(out[16*i:16*i+16], t[:])
	}
	pack(v00, 0); pack(v01, 1); pack(v10, 2); pack(v11, 3)
	pack(m00, 4); pack(m01, 5); pack(m10, 6); pack(m11, 7)
	var res [16]uint64
	for i := 0; i < 16; i++ {
		res[i] = binary.LittleEndian.Uint64(out[8*i : 8*i+8])
	}
	_ = b
	return res
}

func wordsToBytes(st *[16]uint64) []byte {
	b := make([]byte, 128)
	for i := 0; i < 16; i++ {
		binary.LittleEndian.PutUint64(b[8*i:], st[i])
	}
	return b
}


func TestInitializeSSE4(t *testing.T) {
	var st [16]uint64
	initializeSSE4(&st, testKey())
	want := expectedInit(testKey())
	for i := range want {
		if st[i] != want[i] {
			t.Fatalf("initializeSSE4: state[%d] = %#x, want %#x", i, st[i], want[i])
		}
	}
}

func TestInitializeAVX2(t *testing.T) {
	var st [16]uint64
	initializeAVX2(&st, testKey())
	want := expectedInit(testKey())
	for i := range want {
		if st[i] != want[i] {
			t.Fatalf("initializeAVX2: state[%d] = %#x, want %#x", i, st[i], want[i])
		}
	}
}

func TestInitializeSSE4MatchesAVX2(t *testing.T) {
	var a, b [16]uint64
	initializeSSE4(&a, testKey())
	initializeAVX2(&b, testKey())
	if a != b {
		t.Fatalf("initializeSSE4 != initializeAVX2")
	}
}

func BenchmarkInitializeSSE4(b *testing.B) {
	key := testKey()
	var st [16]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		initializeSSE4(&st, key)
	}
}

func BenchmarkInitializeAVX2(b *testing.B) {
	key := testKey()
	var st [16]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		initializeAVX2(&st, key)
	}
}
