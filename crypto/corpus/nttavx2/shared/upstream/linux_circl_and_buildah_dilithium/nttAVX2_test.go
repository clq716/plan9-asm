package dilithium

import (
	"math/rand"
	"testing"
)

const N = 256
const Q = 8380417 // q = 2^23 - 2^13 + 1

// Qinv = -(q^-1) mod 2^32, from upstream field.go.
const Qinv = 4236238847

// Zetas[i] = zeta^brv(i) * R mod q (R = 2^32), from upstream ntt.go.
var Zetas = [256]uint32{
	4193792, 25847, 5771523, 7861508, 237124, 7602457, 7504169,
	466468, 1826347, 2353451, 8021166, 6288512, 3119733, 5495562,
	3111497, 2680103, 2725464, 1024112, 7300517, 3585928, 7830929,
	7260833, 2619752, 6271868, 6262231, 4520680, 6980856, 5102745,
	1757237, 8360995, 4010497, 280005, 2706023, 95776, 3077325,
	3530437, 6718724, 4788269, 5842901, 3915439, 4519302, 5336701,
	3574422, 5512770, 3539968, 8079950, 2348700, 7841118, 6681150,
	6736599, 3505694, 4558682, 3507263, 6239768, 6779997, 3699596,
	811944, 531354, 954230, 3881043, 3900724, 5823537, 2071892,
	5582638, 4450022, 6851714, 4702672, 5339162, 6927966, 3475950,
	2176455, 6795196, 7122806, 1939314, 4296819, 7380215, 5190273,
	5223087, 4747489, 126922, 3412210, 7396998, 2147896, 2715295,
	5412772, 4686924, 7969390, 5903370, 7709315, 7151892, 8357436,
	7072248, 7998430, 1349076, 1852771, 6949987, 5037034, 264944,
	508951, 3097992, 44288, 7280319, 904516, 3958618, 4656075,
	8371839, 1653064, 5130689, 2389356, 8169440, 759969, 7063561,
	189548, 4827145, 3159746, 6529015, 5971092, 8202977, 1315589,
	1341330, 1285669, 6795489, 7567685, 6940675, 5361315, 4499357,
	4751448, 3839961, 2091667, 3407706, 2316500, 3817976, 5037939,
	2244091, 5933984, 4817955, 266997, 2434439, 7144689, 3513181,
	4860065, 4621053, 7183191, 5187039, 900702, 1859098, 909542,
	819034, 495491, 6767243, 8337157, 7857917, 7725090, 5257975,
	2031748, 3207046, 4823422, 7855319, 7611795, 4784579, 342297,
	286988, 5942594, 4108315, 3437287, 5038140, 1735879, 203044,
	2842341, 2691481, 5790267, 1265009, 4055324, 1247620, 2486353,
	1595974, 4613401, 1250494, 2635921, 4832145, 5386378, 1869119,
	1903435, 7329447, 7047359, 1237275, 5062207, 6950192, 7929317,
	1312455, 3306115, 6417775, 7100756, 1917081, 5834105, 7005614,
	1500165, 777191, 2235880, 3406031, 7838005, 5548557, 6709241,
	6533464, 5796124, 4656147, 594136, 4603424, 6366809, 2432395,
	2454455, 8215696, 1957272, 3369112, 185531, 7173032, 5196991,
	162844, 1616392, 3014001, 810149, 1652634, 4686184, 6581310,
	5341501, 3523897, 3866901, 269760, 2213111, 7404533, 1717735,
	472078, 7953734, 1723600, 6577327, 1910376, 6712985, 7276084,
	8119771, 4546524, 5441381, 6144432, 7959518, 6094090, 183443,
	7403526, 1612842, 4834730, 7826001, 3919660, 8332111, 7018208,
	3937738, 1400424, 7534263, 1976782,
}

// montReduceLe2QRef: for x*R <= q*2^32 returns y <= 2q with y = x mod q.
// Transcribed from upstream field.go montReduceLe2Q.
func montReduceLe2QRef(x uint64) uint32 {
	m := (x * Qinv) & 0xffffffff
	return uint32((x + m*uint64(Q)) >> 32)
}

// nttRef is the upstream generic forward NTT (ntt.go nttGeneric).
func nttRef(p *[N]uint32) {
	k := 0
	for l := uint(N / 2); l > 0; l >>= 1 {
		for offset := uint(0); offset < N-l; offset += 2 * l {
			k++
			zeta := uint64(Zetas[k])
			for j := offset; j < offset+l; j++ {
				t := montReduceLe2QRef(zeta * uint64(p[j+l]))
				p[j+l] = p[j] + (2*Q - t)
				p[j] += t
			}
		}
	}
}

func randLe2Q(rng *rand.Rand) [N]uint32 {
	var p [N]uint32
	for i := range p {
		p[i] = uint32(rng.Intn(2 * int(Q)))
	}
	return p
}

func TestNttAVX2(t *testing.T) {
	// Differential against the upstream generic NTT (byte-exact), plus the
	// documented output bound of 18q.
	rng := rand.New(rand.NewSource(0xc05f))
	for i := 0; i < 128; i++ {
		p := randLe2Q(rng)
		want := p
		nttRef(&want)
		var got [N]uint32
		got = p
		nttAVX2(&got)
		for j := 0; j < N; j++ {
			if got[j] > 18*Q {
				t.Fatalf("NTT[%d] = %d > 18q", j, got[j])
			}
			if got[j] != want[j] {
				t.Fatalf("NTT case %d: got[%d]=%d want[%d]=%d", i, j, got[j], j, want[j])
			}
		}
	}
	// Deterministic vector: constant polynomial c has NTT(c) = (c, c, ..., c)
	// because every butterfly satisfies a + t - (a - t) = 2t but with a=t=0
	// coefficients stay c only when zeta*t wraps; simplest exact vector:
	// input all zeros gives all zeros.
	var z [N]uint32
	var wz [N]uint32
	nttRef(&wz)
	nttAVX2(&z)
	for j := 0; j < N; j++ {
		if z[j] != wz[j] {
			t.Fatalf("zero vector mismatch at %d", j)
		}
	}
}

func BenchmarkNttAVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(0xc05f1))
	p := randLe2Q(rng)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nttAVX2(&p)
	}
}
