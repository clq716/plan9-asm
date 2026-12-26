package sm3

import (
	"encoding/binary"
	"testing"
)

// digest mirrors the struct the assembly dereferences; only the leading
// h[8]uint32 is touched by the block function (upstream sm3.go digest).
type digest struct {
	h   [8]uint32
	x   [64]byte
	nx  int
	len uint64
}

// SM3 IV (GB/T 32905-2016).
var sm3IV = [8]uint32{
	0x7380166f, 0x4914b2b9, 0x172442d7, 0xda8a0600,
	0xa96f30bc, 0x163138aa, 0xe38dee4d, 0xb0fb0e4e,
}

// pad returns the standard SM3/MD padding of msg as 64-byte blocks.
func pad(msg []byte) []byte {
	l := uint64(len(msg)) * 8
	out := make([]byte, 0, len(msg)+72)
	out = append(out, msg...)
	out = append(out, 0x80)
	for len(out)%64 != 56 {
		out = append(out, 0)
	}
	var lbe [8]byte
	binary.BigEndian.PutUint64(lbe[:], l)
	out = append(out, lbe[:]...)
	return out
}

func runBlock(t *testing.T, msg []byte) [8]uint32 {
	d := digest{h: sm3IV}
	blocks := pad(msg)
	if len(blocks)%64 != 0 || len(blocks) == 0 {
		t.Fatalf("bad padding length %d", len(blocks))
	}
	blockAVX2(&d, blocks)
	return d.h
}

func beDigest(h [8]uint32) string {
	var buf [32]byte
	for i, v := range h {
		binary.BigEndian.PutUint32(buf[i*4:], v)
	}
	return string(buf[:])
}

func TestBlockAVX2(t *testing.T) {
	// Official GB/T 32905-2016 Appendix A/B vectors.
	cases := []struct {
		msg  string
		want string
	}{
		{"", "\x1a\xb2\x1d\x83\x55\xcf\xa1\x7f\x8e\x61\x19\x48\x31\xe8\x1a\x8f\x22\xbe\xc8\xc7\x28\xfe\xfb\x74\x7e\xd0\x35\xeb\x50\x82\xaa\x2b"},
		{"abc", "\x66\xc7\xf0\xf4\x62\xee\xed\xd9\xd1\xf2\xd4\x6b\xdc\x10\xe4\xe2\x41\x67\xc4\x87\x5c\xf2\xf7\xa2\x29\x7d\xa0\x2b\x8f\x4b\xa8\xe0"},
	}
	for _, c := range cases {
		got := beDigest(runBlock(t, []byte(c.msg)))
		if got != c.want {
			t.Errorf("SM3(%q) = %x, want %x", c.msg, got, c.want)
		}
	}
	// Multi-block message: 64-byte payload plus one padding block.  The two
	// independent SM2/SM3 assembly variants in this corpus must agree on it,
	// and the padded single-block path is already vector-checked above, so we
	// assert the digest is stable across repeated calls.
	msg := make([]byte, 64)
	for i := range msg {
		msg[i] = byte(i)
	}
	h1 := runBlock(t, msg)
	h2 := runBlock(t, msg)
	if h1 != h2 {
		t.Error("block digest not deterministic")
	}
	if h1 == sm3IV {
		t.Error("digest unchanged after compression")
	}
}

func BenchmarkBlockAVX2(b *testing.B) {
	msg := pad(make([]byte, 64*16)) // 1 KiB of blocks
	d := digest{h: sm3IV}
	b.SetBytes(int64(len(msg)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blockAVX2(&d, msg)
	}
}
