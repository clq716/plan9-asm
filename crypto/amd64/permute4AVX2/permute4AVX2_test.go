package keccakx4

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	randv2 "math/rand/v2"
	"testing"
)

// --- Pure-Go Keccak-f[1600] reference ---

var keccakRC = [24]uint64{
	0x0000000000000001, 0x0000000000008082, 0x800000000000808a,
	0x8000000080008000, 0x000000000000808b, 0x0000000080000001,
	0x8000000080008081, 0x8000000000008009, 0x000000000000008a,
	0x0000000000000088, 0x0000000080008009, 0x000000008000000a,
	0x000000008000808b, 0x800000000000008b, 0x8000000000008089,
	0x8000000000008003, 0x8000000000008002, 0x8000000000000080,
	0x000000000000800a, 0x800000008000000a, 0x8000000080008081,
	0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
}

// rotc/piln from tiny_sha3 (Markku-Juhani O. Saarinen, FIPS 202).
var keccakRotc = [24]int{
	1, 3, 6, 10, 15, 21, 28, 36, 45, 55, 2, 14,
	27, 41, 56, 8, 25, 43, 62, 18, 39, 61, 20, 44,
}

var keccakPiln = [24]int{
	10, 7, 11, 17, 18, 3, 5, 16, 8, 21, 24, 4,
	15, 23, 19, 13, 12, 2, 20, 14, 22, 9, 6, 1,
}

func rotl(x uint64, n int) uint64 { return x<<uint(n) | x>>uint(64-n) }

func keccakF1600Ref(a *[25]uint64) {
	var bc [5]uint64
	for r := 0; r < 24; r++ {
		// Theta
		for i := 0; i < 5; i++ {
			bc[i] = a[i] ^ a[i+5] ^ a[i+10] ^ a[i+15] ^ a[i+20]
		}
		for i := 0; i < 5; i++ {
			t := bc[(i+4)%5] ^ rotl(bc[(i+1)%5], 1)
			for j := 0; j < 25; j += 5 {
				a[j+i] ^= t
			}
		}
		// Rho and Pi
		t := a[1]
		for i := 0; i < 24; i++ {
			j := keccakPiln[i]
			bc[0] = a[j]
			a[j] = rotl(t, keccakRotc[i])
			t = bc[0]
		}
		// Chi
		for j := 0; j < 25; j += 5 {
			for i := 0; i < 5; i++ {
				bc[i] = a[j+i]
			}
			for i := 0; i < 5; i++ {
				a[j+i] ^= (^bc[(i+1)%5]) & bc[(i+2)%5]
			}
		}
		// Iota
		a[0] ^= keccakRC[r]
	}
}

// TestReferenceKeccak validates the pure-Go reference against the known
// SHA3-256("") digest before it is used as the oracle.
func TestReferenceKeccak(t *testing.T) {
	var st [25]uint64
	const rate = 136
	st[0] ^= 0x06
	st[rate/8-1] ^= 0x8000000000000000
	keccakF1600Ref(&st)
	var out [32]byte
	binary.LittleEndian.PutUint64(out[0:], st[0])
	binary.LittleEndian.PutUint64(out[8:], st[1])
	binary.LittleEndian.PutUint64(out[16:], st[2])
	binary.LittleEndian.PutUint64(out[24:], st[3])
	want, _ := hexDecode("a7ffc6f8bf1ed76651c14756a061d662f580ff4de43b49fa82d80a4b80f8434a")
	if !bytes.Equal(out[:], want) {
		t.Fatalf("reference keccak broken: %x", out[:])
	}
}

func hexDecode(s string) ([]byte, error) {
	var b []byte
	for i := 0; i+1 < len(s); i += 2 {
		hi := hexVal(s[i])
		lo := hexVal(s[i+1])
		b = append(b, hi<<4|lo)
	}
	return b, nil
}

func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

func interleave(states [4][25]uint64) *State4 {
	var st State4
	for s := 0; s < 4; s++ {
		for i := 0; i < 25; i++ {
			st[i*4+s] = states[s][i]
		}
	}
	return &st
}

func deinterleave(st *State4) [4][25]uint64 {
	var out [4][25]uint64
	for s := 0; s < 4; s++ {
		for i := 0; i < 25; i++ {
			out[s][i] = st[i*4+s]
		}
	}
	return out
}

func TestPermute4AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(0xc065))
	var states [4][25]uint64
	for s := range states {
		for i := range states[s] {
			states[s][i] = rng.Uint64()
		}
	}
	// Include structured lanes: zero state and a fixed pattern.
	states[1] = [25]uint64{}
	for i := range states[2] {
		states[2][i] = uint64(i) | uint64(i)<<8
	}
	var want [4][25]uint64
	for s := 0; s < 4; s++ {
		want[s] = states[s]
		keccakF1600Ref(&want[s])
	}
	st := interleave(states)
	permute4AVX2(st)
	got := deinterleave(st)
	if got != want {
		for s := 0; s < 4; s++ {
			if got[s] != want[s] {
				t.Errorf("lane %d mismatch:\n got %v\nwant %v", s, got[s], want[s])
			}
		}
	}
	// Diagnostic: zero lane against the published keccak-f[1600](0) values.
	var zero [25]uint64
	var zw [25]uint64
	keccakF1600Ref(&zw)
	var zst State4
	permute4AVX2(&zst)
	for s := 0; s < 4; s++ {
		var zg [25]uint64
		for i := 0; i < 25; i++ {
			zg[i] = zst[i*4+s]
		}
		t.Logf("zero asm lane %d = %x %x %x %x", s, zg[0], zg[1], zg[2], zg[3])
	}
	t.Logf("zero ref  = %x %x %x %x", zw[0], zw[1], zw[2], zw[3])
	// Pattern probe: st[i] = i for lane 0 only.
	var pst State4
	for i := 0; i < 25; i++ {
		pst[i*4+0] = uint64(i)
	}
	permute4AVX2(&pst)
	t.Logf("pat asm lane0 = %x %x %x %x %x %x", pst[0], pst[4], pst[8], pst[12], pst[16], pst[20])
	var pw [25]uint64
	for i := 0; i < 25; i++ {
		pw[i] = uint64(i)
	}
	keccakF1600Ref(&pw)
	t.Logf("pat ref lane0 = %x %x %x %x %x %x", pw[0], pw[1], pw[2], pw[3], pw[4], pw[5])
	_ = zero
}

func BenchmarkPermute4AVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(0xc0651))
	st := interleave([4][25]uint64{{
		0x1111111111111111, 0x2222222222222222, 0x3333333333333333,
	}})
	for i := range st {
		st[i] ^= rng.Uint64()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		permute4AVX2(st)
	}
}


// TestUpstreamScalar mirrors upstream TestPermute4MatchesScalar (PCG 42,99):
// asm on random interleaved states vs scalar keccak per lane.
func TestUpstreamScalar(t *testing.T) {
	rng := randv2.New(randv2.NewPCG(42, 99))
	for iter := 0; iter < 100; iter++ {
		var state4 State4
		for i := range state4 {
			state4[i] = rng.Uint64()
		}
		var states [4][25]uint64
		for lane := 0; lane < 25; lane++ {
			for s := 0; s < 4; s++ {
				states[s][lane] = state4[lane*4+s]
			}
		}
		want := states
		for s := 0; s < 4; s++ {
			keccakF1600Ref(&want[s])
		}
		permute4AVX2(&state4)
		var got [4][25]uint64
		for lane := 0; lane < 25; lane++ {
			for s := 0; s < 4; s++ {
				got[s][lane] = state4[lane*4+s]
			}
		}
		for s := 0; s < 4; s++ {
			for lane := 0; lane < 25; lane++ {
				if got[s][lane] != want[s][lane] {
					t.Fatalf("iter %d lane %d word %d: got %x want %x", iter, s, lane, got[s][lane], want[s][lane])
				}
			}
		}
	}
}
