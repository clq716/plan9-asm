package highwayhash

import (
	"math/rand"
	"testing"
)

func fixture(n int) (s [16]uint64, msg []byte) {
	r := rand.New(rand.NewSource(911))
	k := make([]byte, 32)
	r.Read(k)
	initializeGeneric(&s, k)
	msg = make([]byte, n)
	r.Read(msg)
	return
}

func TestUpdate(t *testing.T) {
	for _, n := range []int{0, 32, 64, 96, 1024, 4096, 8192} {
		s, msg := fixture(n)
		want := s
		for i := 0; i < 3; i++ {
			updateGeneric(&want, msg)
			runUpdate(&s, msg)
			if s != want {
				t.Fatalf("state mismatch length %d iteration %d", n, i)
			}
		}
	}
}
func BenchmarkUpdate(b *testing.B) {
	s, msg := fixture(1024)
	b.SetBytes(int64(len(msg)))
	for b.Loop() {
		runUpdate(&s, msg)
	}
}
