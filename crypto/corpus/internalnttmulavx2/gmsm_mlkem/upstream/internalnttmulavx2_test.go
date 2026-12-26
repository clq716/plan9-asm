//go:build amd64 && !purego

package mlkem

import (
	"math/rand"
	"testing"
)

type fieldElement uint16
type nttElement [256]fieldElement

const mlkemQ uint16 = 3329
const mlkemQNegInv uint16 = 3327
const montOne uint16 = 2285 // 2^16 mod q

var gammasMontgomery = [128]fieldElement{
	2226, 1103, 430, 2899, 555, 2774, 843, 2486,
	2078, 1251, 871, 2458, 1550, 1779, 105, 3224,
	422, 2907, 587, 2742, 177, 3152, 3094, 235,
	3038, 291, 2869, 460, 1574, 1755, 1653, 1676,
	3083, 246, 778, 2551, 1159, 2170, 3182, 147,
	2552, 777, 1483, 1846, 2727, 602, 1119, 2210,
	1739, 1590, 644, 2685, 2457, 872, 349, 2980,
	418, 2911, 329, 3000, 3173, 156, 3254, 75,
	817, 2512, 1097, 2232, 603, 2726, 610, 2719,
	1322, 2007, 2044, 1285, 1864, 1465, 384, 2945,
	2114, 1215, 3193, 136, 1218, 2111, 1994, 1335,
	2455, 874, 220, 3109, 2142, 1187, 1670, 1659,
	2144, 1185, 1799, 1530, 2051, 1278, 794, 2535,
	1819, 1510, 2475, 854, 2459, 870, 478, 2851,
	3221, 108, 3021, 308, 996, 2333, 991, 2338,
	958, 2371, 1869, 1460, 1522, 1807, 1628, 1701,
}

var gammas = [128]fieldElement{17, 3312, 2761, 568, 583, 2746, 2649, 680, 1637, 1692, 723, 2606, 2288, 1041, 1100, 2229, 1409, 1920, 2662, 667, 3281, 48, 233, 3096, 756, 2573, 2156, 1173, 3015, 314, 3050, 279, 1703, 1626, 1651, 1678, 2789, 540, 1789, 1540, 1847, 1482, 952, 2377, 1461, 1868, 2687, 642, 939, 2390, 2308, 1021, 2437, 892, 2388, 941, 733, 2596, 2337, 992, 268, 3061, 641, 2688, 1584, 1745, 2298, 1031, 2037, 1292, 3220, 109, 375, 2954, 2549, 780, 2090, 1239, 1645, 1684, 1063, 2266, 319, 3010, 2773, 556, 757, 2572, 2099, 1230, 561, 2768, 2466, 863, 2594, 735, 2804, 525, 1092, 2237, 403, 2926, 1026, 2303, 1143, 2186, 2150, 1179, 2775, 554, 886, 2443, 1722, 1607, 1212, 2117, 1874, 1455, 1029, 2300, 2110, 1219, 2935, 394, 885, 2444, 2154, 1175}

// gammaMulTable = [montOne, gamma[0], montOne, gamma[1], ...], consumed by the
// assembly (upstream emmansun/gmsm mlkem/field_amd64.go).
var gammaMulTable [256]fieldElement

func init() {
	for i, g := range gammasMontgomery {
		gammaMulTable[2*i] = fieldElement(montOne)
		gammaMulTable[2*i+1] = g
	}
}

func fieldReduceOnce(a uint16) fieldElement {
	x := a - mlkemQ
	x += (x >> 15) * mlkemQ
	return fieldElement(x)
}

func fieldAdd(a, b fieldElement) fieldElement {
	return fieldReduceOnce(uint16(a + b))
}

const barrettMultiplier = 5039 // 2^12 * 2^12 / q
const barrettShift = 24

func fieldReduce(a uint32) fieldElement {
	quotient := uint32((uint64(a) * barrettMultiplier) >> barrettShift)
	return fieldReduceOnce(uint16(a - quotient*uint32(mlkemQ)))
}

func fieldMul(a, b fieldElement) fieldElement {
	return fieldReduce(uint32(a) * uint32(b))
}

func fieldMontReduce(a uint32) fieldElement {
	t := uint16(a) * mlkemQNegInv
	return fieldReduceOnce(uint16((a + uint32(t)*3329) >> 16))
}

func fieldMontMul(a, b fieldElement) fieldElement {
	return fieldMontReduce(uint32(a) * uint32(b))
}

func fieldAddMontMul(a, b, c, d fieldElement) fieldElement {
	return fieldAdd(fieldMontMul(a, b), fieldMontMul(c, d))
}

// nttMontMulRef: upstream field_mont.go nttMontMul.
func nttMontMulRef(out, lhs, rhs *nttElement) {
	for i := 0; i < 256; i += 2 {
		a0, a1 := lhs[i], lhs[i+1]
		b0, b1 := rhs[i], rhs[i+1]
		out[i] = fieldAddMontMul(a0, b0, fieldMontMul(a1, b1), gammasMontgomery[i/2])
		out[i+1] = fieldAddMontMul(a0, b1, a1, b0)
	}
}

// nttMulAccGenericRef: upstream field.go nttMulAccGeneric.
func nttMulAccGenericRef(acc, lhs, rhs *nttElement) {
	for i := 0; i < 256; i += 2 {
		a0, a1 := lhs[i], lhs[i+1]
		b0, b1 := rhs[i], rhs[i+1]
		acc[i] = fieldAdd(acc[i], fieldAddMul(a0, b0, fieldMul(a1, b1), gammas[i/2]))
		acc[i+1] = fieldAdd(acc[i+1], fieldAddMul(a0, b1, a1, b0))
	}
}

func fieldAddMul(a, b, c, d fieldElement) fieldElement {
	x := uint32(a) * uint32(b)
	x += uint32(c) * uint32(d)
	return fieldReduce(x)
}

func TestFieldSanity(t *testing.T) {
	if fieldMontMul(2285, 2285) != 2285 { // MontMul(r, r) = r
		t.Fatalf("fieldMontMul(r, r) = %d want 2285", fieldMontMul(2285, 2285))
	}
	if fieldMontMul(1, 2285) != 1 { // MontMul(1, r) = 1
		t.Fatalf("fieldMontMul(1, r) = %d want 1", fieldMontMul(1, 2285))
	}
	if fieldAdd(3328, 1) != 0 {
		t.Fatalf("fieldAdd(q-1, 1) = %d want 0", fieldAdd(3328, 1))
	}
}

func randomNtt(rng *rand.Rand) (v nttElement) {
	for i := range v {
		v[i] = fieldElement(rng.Intn(3329))
	}
	return
}

func TestInternalNTTMulAVX2(t *testing.T) {
	// explicit fixed vector: zero rhs gives a zero product
	var zero nttElement
	lhs := randomNtt(rand.New(rand.NewSource(1)))
	var out nttElement
	internalNTTMulAVX2(&out, &lhs, &zero)
	for i, v := range out {
		if v != 0 {
			t.Fatalf("zero rhs: out[%d] = %d want 0", i, v)
		}
	}
	// all-(r) inputs: MontMul(r, r) = r, gamma lane MontMul(r, gammaMont) = gamma
	// (interleaved pairing yields the reference values below)
	var rEls nttElement
	for i := range rEls {
		rEls[i] = fieldElement(montOne)
	}
	internalNTTMulAVX2(&out, &rEls, &rEls)
	var want nttElement
	nttMontMulRef(&want, &rEls, &rEls)
	for i := range out {
		if out[i] != want[i] {
			t.Fatalf("all-r: out[%d] = %d want %d", i, out[i], want[i])
		}
	}
	// differential against the upstream pure Go reference (field_mont.go)
	rng := rand.New(rand.NewSource(20261225))
	for iter := 0; iter < 200; iter++ {
		l := randomNtt(rng)
		r := randomNtt(rng)
		var got, w nttElement
		internalNTTMulAVX2(&got, &l, &r)
		nttMontMulRef(&w, &l, &r)
		for i := range got {
			if got[i] != w[i] {
				t.Fatalf("iter %d: out[%d] = %d want %d", iter, i, got[i], w[i])
			}
		}
	}
}

func BenchmarkInternalNTTMulAVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(42))
	l := randomNtt(rng)
	r := randomNtt(rng)
	var out nttElement
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		internalNTTMulAVX2(&out, &l, &r)
	}
}
