// Adapted from cloudflare/circl/src/dh/sidh/internal/p751/arith_test.go.
package p751

import (
	"math/rand"
	"testing"
)

var benchZ = FpX2{1595347748594595712, 10854920567160033970, 16877102267020034574, 12435724995376660096, 3757940912203224231, 8251999420280413600, 3648859773438820227, 17622716832674727914, 11029567000887241528, 11216190007549447055, 17606662790980286987, 4720707159513626555, 12887743598335030915, 14954645239176589309, 14178817688915225254, 1191346797768989683, 12629157932334713723, 6348851952904485603, 16444232588597434895, 7809979927681678066, 14642637672942531613, 3092657597757640067, 10160361564485285723, 240071237}

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		var x FpX2
		for j := 0; j < 2*FpWords; j++ {
			x[j] = rng.Uint64()
		}
		if i == 0 {
			x = FpX2{}
		}
		if i == 1 {
			x = benchZ
		}

		var got, want FpX2
		y := benchZ
		if i == 2 {
			y = x
		}
		if i == 3 {
			y = FpX2{}
		}
		reference(&want, &x, &y)
		sulP751(&got, &x, &y)
		if got != want {
			t.Fatalf("case %d, got %x, want %x", i, got, want)
		}
	}
}
func Measure(b *testing.B) {
	x, y := benchZ, benchZ
	var out FpX2
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sulP751(&out, &x, &y)
	}
}
