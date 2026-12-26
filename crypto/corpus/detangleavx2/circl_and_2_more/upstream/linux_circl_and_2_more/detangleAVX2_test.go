package common

import (
	"math/rand"
	"testing"
)

// Fixed permutation vector generated from the real assembly on the amd64
// remote host (input p[i]=int16(i); table[j] is the source index whose value
// lands at position j). detangle is the inverse permutation of tangle.
var DetangleTable = [256]int{
	0, 16, 32, 48, 1, 17, 33, 49, 2, 18, 34, 50, 3, 19, 35, 51,
	4, 20, 36, 52, 5, 21, 37, 53, 6, 22, 38, 54, 7, 23, 39, 55,
	8, 24, 40, 56, 9, 25, 41, 57, 10, 26, 42, 58, 11, 27, 43, 59,
	12, 28, 44, 60, 13, 29, 45, 61, 14, 30, 46, 62, 15, 31, 47, 63,
	64, 80, 96, 112, 65, 81, 97, 113, 66, 82, 98, 114, 67, 83, 99, 115,
	68, 84, 100, 116, 69, 85, 101, 117, 70, 86, 102, 118, 71, 87, 103, 119,
	72, 88, 104, 120, 73, 89, 105, 121, 74, 90, 106, 122, 75, 91, 107, 123,
	76, 92, 108, 124, 77, 93, 109, 125, 78, 94, 110, 126, 79, 95, 111, 127,
	128, 144, 160, 176, 129, 145, 161, 177, 130, 146, 162, 178, 131, 147, 163, 179,
	132, 148, 164, 180, 133, 149, 165, 181, 134, 150, 166, 182, 135, 151, 167, 183,
	136, 152, 168, 184, 137, 153, 169, 185, 138, 154, 170, 186, 139, 155, 171, 187,
	140, 156, 172, 188, 141, 157, 173, 189, 142, 158, 174, 190, 143, 159, 175, 191,
	192, 208, 224, 240, 193, 209, 225, 241, 194, 210, 226, 242, 195, 211, 227, 243,
	196, 212, 228, 244, 197, 213, 229, 245, 198, 214, 230, 246, 199, 215, 231, 247,
	200, 216, 232, 248, 201, 217, 233, 249, 202, 218, 234, 250, 203, 219, 235, 251,
	204, 220, 236, 252, 205, 221, 237, 253, 206, 222, 238, 254, 207, 223, 239, 255,
};

// Reference semantics: out[j] = in[table[j]].
func refDetangle(in *[256]int16) [256]int16 {
	var out [256]int16
	for j := 0; j < 256; j++ {
		out[j] = in[DetangleTable[j]]
	}
	return out
}

func TestDetangleVector(t *testing.T) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i)
	}
	want := refDetangle(&p)
	got := p
	detangleAVX2(&got)
	if got != want {
		t.Fatalf("identity vector: got %v want %v", got[:8], want[:8])
	}
	rng := rand.New(rand.NewSource(2837961))
	for i := 0; i < 16; i++ {
		var x [256]int16
		for j := range x {
			x[j] = int16(rng.Intn(65536) - 32768)
		}
		w := refDetangle(&x)
		g := x
		detangleAVX2(&g)
		if g != w {
			t.Fatalf("round %d: got %v want %v", i, g[:8], w[:8])
		}
	}
}

func BenchmarkDetangle(b *testing.B) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		detangleAVX2(&p)
	}
}

