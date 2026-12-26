package dilithium

import (
	"math/rand"
	"testing"
)

const QD = 8380417

func refExceeds(p *[256]uint32, bound uint32) uint8 {
	for i := 0; i < 256; i++ {
		x := int32((QD - 1) / 2 - int32(p[i]))
		x ^= (x >> 31)
		x = int32((QD-1)/2) - x
		if uint32(x) >= bound {
			return 1
		}
	}
	return 0
}

func TestExceedsAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(506))
	for iter := 0; iter < 200; iter++ {
		var p [256]uint32
		bound := uint32(rng.Intn(QD))
		mode := iter % 4
		for i := range p {
			switch mode {
			case 0: // random small (central reps below bound)
				p[i] = uint32(rng.Intn(int(bound) + 1))
			case 1: // values above (Q-1)/2 wrap to small norms
				p[i] = uint32(QD - 1 - rng.Intn(int(bound)+1))
			case 2: // fully random
				p[i] = rng.Uint32() % QD
			default: // guaranteed exceed
				p[i] = uint32(rng.Intn(QD))
			}
		}
		if mode == 3 {
			p[128] = 0
		}
		got := exceedsAVX2(&p, bound)
		want := refExceeds(&p, bound)
		if got != want {
			t.Fatalf("iter %d mode %d bound %d: got %d want %d", iter, mode, bound, got, want)
		}
	}
}

func BenchmarkExceedsAVX2(b *testing.B) {
	var p [256]uint32
	rng := rand.New(rand.NewSource(1))
	for i := range p {
		p[i] = rng.Uint32() % QD
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		exceedsAVX2(&p, 1000)
	}
}
