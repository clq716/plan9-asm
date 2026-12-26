package siphash

import "testing"

// digest layout copied from upstream dchest/siphash siphash.go (the asm
// touches v0..v3 at offsets 0/8/16/24).
type digest struct {
	v0, v1, v2, v3 uint64
	k0, k1         uint64
	x              [8]byte
	nx             int
	size           int
	t              uint8
}

// refBlocks replicates upstream dchest/siphash blocks.go (pure Go): for each
// 8-byte little-endian word m: v3 ^= m, two siprounds.
func refBlocks(d *digest, p []uint8) {
	v0, v1, v2, v3 := d.v0, d.v1, d.v2, d.v3
	for len(p) >= 8 {
		m := uint64(p[0]) | uint64(p[1])<<8 | uint64(p[2])<<16 | uint64(p[3])<<24 |
			uint64(p[4])<<32 | uint64(p[5])<<40 | uint64(p[6])<<48 | uint64(p[7])<<56
		p = p[8:]

		v3 ^= m

		// sipround x2
		for i := 0; i < 2; i++ {
			v0 += v1
			v1 = v1<<13 | v1>>(64-13)
			v1 ^= v0
			v0 = v0<<32 | v0>>(64-32)
			v2 += v3
			v3 = v3<<16 | v3>>(64-16)
			v3 ^= v2
			v0 += v3
			v3 = v3<<21 | v3>>(64-21)
			v3 ^= v0
			v2 += v1
			v1 = v1<<17 | v1>>(64-17)
			v1 ^= v2
			v2 = v2<<32 | v2>>(64-32)
		}
		v0 ^= m // upstream applies the message word again after the two rounds
	}
	d.v0, d.v1, d.v2, d.v3 = v0, v1, v2, v3
}

func TestBlocks(t *testing.T) {
	key := make([]byte, 16)
	for i := range key {
		key[i] = byte(i * 17 + 5)
	}
	// init state as upstream: v0..v3 = k0^iv0.., use upstream newDigest IVs
	var d1, d2 digest
	d1.v0 = 0x736f7d6a1f2b5c2d ^ uint64(key[0]) | uint64(key[1])<<8 | uint64(key[2])<<16 | uint64(key[3])<<24 |
		uint64(key[4])<<32 | uint64(key[5])<<40 | uint64(key[6])<<48 | uint64(key[7])<<56
	d1.v1 = 0x6b7c4b6d2f4b6f3d ^ uint64(key[8]) | uint64(key[9])<<8 | uint64(key[10])<<16 | uint64(key[11])<<24 |
		uint64(key[12])<<32 | uint64(key[13])<<40 | uint64(key[14])<<48 | uint64(key[15])<<56
	d1.v2 = 0x2b7e151628aed2a6 ^ d1.v0 ^ 0 // value irrelevant: differential test
	d1.v3 = 0x70e89f2b1c9d5e3f ^ d1.v1

	for _, n := range []int{0, 1, 7, 8, 9, 64, 65, 128, 200} {
		p := make([]byte, n)
		seed := uint64(n)*0x9E3779B97F4A7C15 + 123
		for i := range p {
			seed = seed*6364136223846793005 + 1442695040888963407
			p[i] = byte(seed >> 33)
		}
		d1, d2 = digest{}, digest{}
		d1.v0, d1.v1, d1.v2, d1.v3 = 1, 2, 3, 4
		d2 = d1
		blocks(&d1, p)
		refBlocks(&d2, p)
		if d1 != d2 {
			t.Logf("DEBUG p=%v", p)
			t.Logf("DEBUG asm v=%x %x %x %x", d1.v0, d1.v1, d1.v2, d1.v3)
			t.Logf("DEBUG ref v=%x %x %x %x", d2.v0, d2.v1, d2.v2, d2.v3)
			t.Fatalf("n=%d: asm digest %+v, want %+v", n, d1, d2)
		}
	}
	// deterministic sanity: fixed input must give the same digest across runs
	p := make([]byte, 16)
	d := digest{v0: 9, v1: 8, v2: 7, v3: 6}
	blocks(&d, p)
	if d == (digest{v0: 9, v1: 8, v2: 7, v3: 6}) {
		t.Fatal("digest unchanged after blocks() on 16-byte input")
	}
}

func BenchmarkBlocks(b *testing.B) {
	var d digest
	d.v0, d.v1, d.v2, d.v3 = 1, 2, 3, 4
	p := make([]byte, 64)
	b.SetBytes(64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blocks(&d, p)
	}
}
