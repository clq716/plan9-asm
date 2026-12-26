// Adapted from cloudflare/circl/src/ecc/p384/arith_test.go.
package p384

import (
	"math/rand"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for _, cond := range []int{-2, -1, 1, 2, 0} {
		var x, y fp384
		rng.Read(x[:])
		rng.Read(y[:])
		got := x
		fp384Cmov(&got, &y, cond)
		want := x
		if cond != 0 {
			want = y
		}
		if got != want {
			t.Fatalf("condition %d, got %x, want %x", cond, got, want)
		}
	}
}

func Measure(b *testing.B) {
	x := fp384{2, 4, 32, 49, 57, 61}
	y := fp384{82, 9, 7, 2, 8, 1}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fp384Cmov(&x, &y, 1)
	}
}
