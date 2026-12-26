package keccakx4

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

type State4 [100]uint64

func refXorIn4(state *State4, ins [4][]byte, lanes int) {
	for i := 0; i < lanes; i++ {
		for s := 0; s < 4; s++ {
			state[i*4+s] ^= binary.LittleEndian.Uint64(ins[s][i*8:])
		}
	}
}

func TestXorIn4AVX2Fixed(t *testing.T) {
	var st State4
	var ins [4][]byte
	for i := range ins {
		ins[i] = make([]byte, 25*8)
		for j := range ins[i] {
			ins[i][j] = byte(i*37 + j)
		}
	}
	lanes := 25
	xorIn4AVX2(&st, &ins[0][0], &ins[1][0], &ins[2][0], &ins[3][0], lanes)
	for i := 0; i < lanes; i++ {
		for s := 0; s < 4; s++ {
			want := binary.LittleEndian.Uint64(ins[s][i*8:]) // state started at zero
			if st[i*4+s] != want {
				t.Fatalf("lane %d stream %d: got %#x want %#x", i, s, st[i*4+s], want)
			}
		}
	}
}

func TestXorIn4AVX2RandomAccumulate(t *testing.T) {
	rng := rand.New(rand.NewSource(20261223))
	laneSet := []int{1, 2, 3, 4, 5, 6, 7, 8, 17, 25} // includes 4-block tail paths
	for iter := 0; iter < 100; iter++ {
		var st, want State4
		for i := range st {
			st[i] = rng.Uint64()
			want[i] = st[i]
		}
		lanes := laneSet[iter%len(laneSet)]
		var ins [4][]byte
		for s := 0; s < 4; s++ {
			ins[s] = make([]byte, lanes*8)
			rng.Read(ins[s])
		}
		xorIn4AVX2(&st, &ins[0][0], &ins[1][0], &ins[2][0], &ins[3][0], lanes)
		xorIn4AVX2(&st, &ins[0][0], &ins[1][0], &ins[2][0], &ins[3][0], lanes)
		refXorIn4(&want, ins, lanes)
		refXorIn4(&want, ins, lanes)
		for i := range st {
			if st[i] != want[i] {
				t.Fatalf("iter %d word %d: got %#x want %#x", iter, i, st[i], want[i])
			}
		}
	}
}

func BenchmarkXorIn4AVX2(b *testing.B) {
	var st State4
	ins := [4][]byte{make([]byte, 200), make([]byte, 200), make([]byte, 200), make([]byte, 200)}
	for s := range ins {
		for j := range ins[s] {
			ins[s][j] = byte(j)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorIn4AVX2(&st, &ins[0][0], &ins[1][0], &ins[2][0], &ins[3][0], 17)
	}
}
