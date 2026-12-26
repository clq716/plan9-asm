package keccakx4

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// State4 layout per asm: word i*4+s holds lane i of stream s (see upstream
// emmansun/gmsm internal/keccakx4/state.go, State4 = [100]uint64).
type State4 [100]uint64

func refCopyOut4(state *State4, outs [4][]byte, lanes int) {
	for i := 0; i < lanes; i++ {
		for s := 0; s < 4; s++ {
			binary.LittleEndian.PutUint64(outs[s][i*8:], state[i*4+s])
		}
	}
}

func TestCopyOut4AVX2Fixed(t *testing.T) {
	var st State4
	for i := range st {
		st[i] = uint64(i)*0x9E3779B97F4A7C15 + 0x1234
	}
	lanes := 25
	var got [4][]byte
	var want [4][]byte
	for s := 0; s < 4; s++ {
		got[s] = make([]byte, lanes*8+16)
		want[s] = make([]byte, lanes*8)
		for i := range got[s] {
			got[s][i] = 0xA5
		}
	}
	copyOut4AVX2(&st, &got[0][0], &got[1][0], &got[2][0], &got[3][0], lanes)
	refCopyOut4(&st, [4][]byte{want[0], want[1], want[2], want[3]}, lanes)
	for s := 0; s < 4; s++ {
		for i := 0; i < lanes*8; i++ {
			if got[s][i] != want[s][i] {
				t.Fatalf("stream %d byte %d: got %#x want %#x", s, i, got[s][i], want[s][i])
			}
		}
		for i := lanes * 8; i < len(got[s]); i++ {
			if got[s][i] != 0xA5 {
				t.Fatalf("stream %d: out-of-range byte %d overwritten: %#x", s, i, got[s][i])
			}
		}
	}
	for s := 0; s < 4; s++ {
		v := binary.LittleEndian.Uint64(got[s][:8])
		if v != st[0*4+s] {
			t.Fatalf("stream %d lane 0: got %#x want %#x", s, v, st[0*4+s])
		}
	}
}

func TestCopyOut4AVX2Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20261222))
	laneSet := []int{1, 3, 4, 5, 7, 8, 17, 25}
	for iter := 0; iter < 100; iter++ {
		var st State4
		for i := range st {
			st[i] = rng.Uint64()
		}
		lanes := laneSet[iter%len(laneSet)]
		var got, want [4][]byte
		for s := 0; s < 4; s++ {
			got[s] = make([]byte, lanes*8)
			want[s] = make([]byte, lanes*8)
		}
		copyOut4AVX2(&st, &got[0][0], &got[1][0], &got[2][0], &got[3][0], lanes)
		refCopyOut4(&st, [4][]byte{want[0], want[1], want[2], want[3]}, lanes)
		for s := 0; s < 4; s++ {
			for i := range got[s] {
				if got[s][i] != want[s][i] {
					t.Fatalf("iter %d stream %d byte %d mismatch (lanes=%d)", iter, s, i, lanes)
				}
			}
		}
	}
}

func BenchmarkCopyOut4AVX2(b *testing.B) {
	var st State4
	for i := range st {
		st[i] = uint64(i)
	}
	outs := [4][]byte{make([]byte, 200), make([]byte, 200), make([]byte, 200), make([]byte, 200)}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copyOut4AVX2(&st, &outs[0][0], &outs[1][0], &outs[2][0], &outs[3][0], 17)
	}
}
