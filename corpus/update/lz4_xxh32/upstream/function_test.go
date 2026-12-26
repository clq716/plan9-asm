// Adapted from pierrec/lz4/src/internal/xxh32/xxh32zero_diff_test.go for the isolated assembly entry.
package xxh32

import (
	"math/rand"
	"testing"
)

func TestUpdateVsGo(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	input := make([]byte, 1024)
	rng.Read(input)

	var buf [16]byte
	rng.Read(buf[:])

	splits := [][2]int{{0, 1024}, {16, 1008}, {160, 864}, {1024, 0}, {0, 0}, {16, 0}}
	for _, s := range splits {
		vAsm := [4]uint32{1, 2, 3, 4}
		vGo := vAsm
		update(&vAsm, &buf, input[:s[0]])
		update(&vAsm, nil, input[s[0]:s[0]+s[1]])
		updateGo(&vGo, &buf, input[:s[0]])
		updateGo(&vGo, nil, input[s[0]:s[0]+s[1]])
		if vAsm != vGo {
			t.Fatalf("split %v: asm %v != go %v", s, vAsm, vGo)
		}
	}
}

func BenchmarkUpdate(b *testing.B) {
	input := make([]byte, 64<<10)
	rand.New(rand.NewSource(3)).Read(input)
	v := [4]uint32{1, 2, 3, 4}
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		update(&v, nil, input)
	}
}
