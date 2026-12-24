package mldsa

import (
	"math/rand"
	"testing"
)

type fieldElement uint32
type nttElement [256]fieldElement

const mldsaQ uint32 = 8380417
const mldsaQNegInv uint32 = 4236238847 // -q^-1 mod 2^32

func fieldReduceOnce(a uint32) fieldElement {
	x := a - mldsaQ
	x += (x >> 31) * mldsaQ
	return fieldElement(x)
}

func fieldAdd(a, b fieldElement) fieldElement {
	return fieldReduceOnce(uint32(a + b))
}

// fieldReduce: FIPS 204 MontgomeryReduce.
func fieldReduce(a uint64) fieldElement {
	t := uint32(a) * mldsaQNegInv
	return fieldReduceOnce(uint32((a + uint64(t)*uint64(mldsaQ)) >> 32))
}

func fieldMul(a, b fieldElement) fieldElement {
	return fieldReduce(uint64(a) * uint64(b))
}

// refNTTMulAcc: upstream field.go nttMulAccGeneric.
func refNTTMulAcc(acc, lhs, rhs *nttElement) {
	for i, v := range lhs {
		acc[i] = fieldAdd(acc[i], fieldMul(v, rhs[i]))
	}
}

func randomNtt(rng *rand.Rand) (v nttElement) {
	for i := range v {
		v[i] = fieldElement(rng.Uint32() % mldsaQ)
	}
	return
}

func TestNTTMulAccAVX2(t *testing.T) {
	// differential against the upstream pure Go reference
	rng := rand.New(rand.NewSource(20261227))
	for iter := 0; iter < 200; iter++ {
		l := randomNtt(rng)
		r := randomNtt(rng)
		got := randomNtt(rng)
		w := got
		nttMulAccAVX2(&l, &r, &got)
		refNTTMulAcc(&w, &l, &r)
		for i := range got {
			if got[i] != w[i] {
				t.Fatalf("iter %d: acc[%d] = %d want %d (lhs=%d rhs=%d accIn=%d)", iter, i, got[i], w[i], l[i], r[i], w[i])
			}
		}
	}

	// explicit fixed vector: fieldElements live in the Montgomery domain
	// (fieldMul(a,b) = a*b*r^-1 mod q), so ones*ones into a zero accumulator
	// gives MontMul(1,1) = r^-1 mod q = 8265825 (cross-checked against the
	// upstream reference on 200 random inputs); a second accumulation gives
	// fieldAdd(8265825, 8265825) = 8151233.
	{
		var onesL, onesR, acc2 nttElement
		for i := range onesL {
			onesL[i] = 1
			onesR[i] = 1
		}
		nttMulAccAVX2(&onesL, &onesR, &acc2)
		for i, v := range acc2 {
			if v != 8265825 {
				t.Fatalf("ones: acc[%d] = %d want 8265825", i, v)
			}
		}
		nttMulAccAVX2(&onesL, &onesR, &acc2)
		for i, v := range acc2 {
			if v != 8151233 {
				t.Fatalf("twice: acc[%d] = %d want 8151233", i, v)
			}
		}
	}
}


func BenchmarkNTTMulAccAVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(44))
	l := randomNtt(rng)
	r := randomNtt(rng)
	acc := randomNtt(rng)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nttMulAccAVX2(&l, &r, &acc)
	}
}
