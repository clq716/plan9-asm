package parquet

import (
	"math"
	"math/rand"
	"testing"
)

// TestBoundaryInputs covers NaN values: they are ignored unless every value is NaN.
func TestBoundaryInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(342))
	for n := 1; n <= 70; n++ {
		for lead := 0; lead <= n; lead++ {
			dict := make([]float32, n)
			indexes := make([]int32, n)
			for i, p := range rng.Perm(n) {
				indexes[i] = int32(p)
			}
			min, max := float32(math.Inf(1)), float32(math.Inf(-1))
			for i, p := range indexes {
				v := rng.Float32()*8 - 4
				if i < lead || i > lead && rng.Intn(5) == 0 {
					dict[p] = float32(math.NaN())
					continue
				}
				dict[p] = v
				if v < min {
					min = v
				}
				if v > max {
					max = v
				}
			}
			gotMin, gotMax, err := dictionaryBoundsFloat32(dict, indexes)
			if err != testOK {
				t.Fatalf("n=%d lead=%d: err=%d", n, lead, err)
			}
			if lead == n {
				if gotMin == gotMin || gotMax == gotMax {
					t.Fatalf("n=%d all NaN: got (%v, %v)", n, gotMin, gotMax)
				}
			} else if gotMin != min || gotMax != max {
				t.Fatalf("n=%d lead=%d: got (%v, %v) want (%v, %v)", n, lead, gotMin, gotMax, min, max)
			}
			for _, bad := range []int32{int32(n), -1} {
				k := rng.Intn(n)
				saved := indexes[k]
				indexes[k] = bad
				if _, _, err := dictionaryBoundsFloat32(dict, indexes); err != testIndexOutOfBounds {
					t.Fatalf("n=%d lead=%d index[%d]=%d: err=%d", n, lead, k, bad, err)
				}
				indexes[k] = saved
			}
		}
	}
}
