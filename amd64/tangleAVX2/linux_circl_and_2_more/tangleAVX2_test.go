package common

import (
	"math/rand"
	"testing"
)

// Fixed permutation vector generated from the real assembly on the amd64
// remote host (input p[i]=int16(i); table[j] is the source index whose value
// lands at position j). detangle is the inverse permutation of tangle.
var TangleTable = [256]int{
	0, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 48, 52, 56, 60,
	1, 5, 9, 13, 17, 21, 25, 29, 33, 37, 41, 45, 49, 53, 57, 61,
	2, 6, 10, 14, 18, 22, 26, 30, 34, 38, 42, 46, 50, 54, 58, 62,
	3, 7, 11, 15, 19, 23, 27, 31, 35, 39, 43, 47, 51, 55, 59, 63,
	64, 68, 72, 76, 80, 84, 88, 92, 96, 100, 104, 108, 112, 116, 120, 124,
	65, 69, 73, 77, 81, 85, 89, 93, 97, 101, 105, 109, 113, 117, 121, 125,
	66, 70, 74, 78, 82, 86, 90, 94, 98, 102, 106, 110, 114, 118, 122, 126,
	67, 71, 75, 79, 83, 87, 91, 95, 99, 103, 107, 111, 115, 119, 123, 127,
	128, 132, 136, 140, 144, 148, 152, 156, 160, 164, 168, 172, 176, 180, 184, 188,
	129, 133, 137, 141, 145, 149, 153, 157, 161, 165, 169, 173, 177, 181, 185, 189,
	130, 134, 138, 142, 146, 150, 154, 158, 162, 166, 170, 174, 178, 182, 186, 190,
	131, 135, 139, 143, 147, 151, 155, 159, 163, 167, 171, 175, 179, 183, 187, 191,
	192, 196, 200, 204, 208, 212, 216, 220, 224, 228, 232, 236, 240, 244, 248, 252,
	193, 197, 201, 205, 209, 213, 217, 221, 225, 229, 233, 237, 241, 245, 249, 253,
	194, 198, 202, 206, 210, 214, 218, 222, 226, 230, 234, 238, 242, 246, 250, 254,
	195, 199, 203, 207, 211, 215, 219, 223, 227, 231, 235, 239, 243, 247, 251, 255,
};

// Reference semantics: out[j] = in[table[j]].
func refTangle(in *[256]int16) [256]int16 {
	var out [256]int16
	for j := 0; j < 256; j++ {
		out[j] = in[TangleTable[j]]
	}
	return out
}

func TestTangleVector(t *testing.T) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i)
	}
	want := refTangle(&p)
	got := p
	tangleAVX2(&got)
	if got != want {
		t.Fatalf("identity vector: got %v want %v", got[:8], want[:8])
	}
	rng := rand.New(rand.NewSource(2837961))
	for i := 0; i < 16; i++ {
		var x [256]int16
		for j := range x {
			x[j] = int16(rng.Intn(65536) - 32768)
		}
		w := refTangle(&x)
		g := x
		tangleAVX2(&g)
		if g != w {
			t.Fatalf("round %d: got %v want %v", i, g[:8], w[:8])
		}
	}
}

func BenchmarkTangle(b *testing.B) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tangleAVX2(&p)
	}
}

