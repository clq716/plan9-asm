// Shared by the base58 encoders. A "limb" is a group of five base58 digits, a
// number below D = 58^5. Four limbs share a vector, most significant first.
#include <arm_neon.h>
#include "base58_enc.h"

#define D 656356768
#define INLINE static inline __attribute__((always_inline))
#define MAXV 5

// 32-bit factors, used by lane
#define MUL0 {0, D, 1307386003 /* 2^42/58^2 */, 58 * 58}
#define MUL1 {37025581 /* 2^31/58 */, 58, 565 /* 2^15/58 */, 0}

// Sum of the products of the input words first..n-1 with a pair of table columns.
INLINE uint64x2_t column(const uint32x4_t *in, const uint32_t *tab, int first, int n) {
	uint64x2_t s = vdupq_n_u64(0);
#pragma clang loop unroll(full)
	for (int j = first; j < n; j += 2) {
		uint32x4_t t = vld1q_u32(tab + 2 * j), x = in[j / 4];
		if (j % 4 == 0) {
			s = vmlal_laneq_u32(s, vget_low_u32(t), x, 0);
			if (j + 1 < n)
				s = vmlal_high_laneq_u32(s, t, x, 1);
		} else {
			s = vmlal_laneq_u32(s, vget_low_u32(t), x, 2);
			if (j + 1 < n)
				s = vmlal_high_laneq_u32(s, t, x, 3);
		}
	}
	return s;
}

// Sums x = q*D + r of four limbs (a: the first two). The quotients are below
// 2^35 and come from double arithmetic with a reciprocal that is a little too
// small, so q may be one too small and r is below 2*D.
typedef struct { uint64x2_t qa, qb; uint32x4_t r; } quot;

#define estimate(x, inv, lane) vcvtq_u64_f64(vmulq_laneq_f64(vcvtq_f64_u64(x), inv, lane))

INLINE uint32x4_t low(uint64x2_t a, uint64x2_t b) {
	return vuzp1q_u32(vreinterpretq_u32_u64(a), vreinterpretq_u32_u64(b));
}

INLINE quot divide(uint64x2_t a, uint64x2_t b, float64x2_t inv, uint32x4_t dv) {
	quot s = {estimate(a, inv, 0), estimate(b, inv, 0)};
	s.r = vmlsq_u32(low(a, b), low(s.qa, s.qb), dv);
	return s;
}

// The same when the first two sums are zero.
INLINE quot divide_hi(uint64x2_t b, float64x2_t inv, uint32x4_t dv) {
	uint64x2_t z = vdupq_n_u64(0);
	quot s = {z, estimate(b, inv, 0)};
	s.r = vmlsq_u32(low(z, b), low(z, s.qb), dv);
	return s;
}

#define NEXT(a, b) vextq_u32(a, b, 1) // the limbs one place further down

// The limbs of n vectors of quotients and remainders: y = r + (quotient of the
// next limb) is below 2^36 and divided exactly with the reciprocal rounded up,
// y = p*D + s; then limb = s + (p of the next limb), which is below D + 64.
// The result says whether a limb reached D and needs a carry (rare). The
// lanes 0 and 1 of the first vector are not used and stay zero.
INLINE uint32_t limbs(uint32x4_t *z, const quot *q, int n, float64x2_t inv, uint32x4_t dv) {
	uint64x2_t z64 = vdupq_n_u64(0);
	uint32x4_t zero = vdupq_n_u32(0), s[MAXV], p[MAXV], e = zero;
#pragma clang loop unroll(full)
	for (int i = 0; i < n; i++) {
		uint64x2_t ya = vaddw_u32(vextq_u64(q[i].qa, q[i].qb, 1), vget_low_u32(q[i].r));
		uint64x2_t yb = vaddw_high_u32(vextq_u64(q[i].qb, i + 1 < n ? q[i + 1].qa : z64, 1), q[i].r);
		uint64x2_t pa = estimate(ya, inv, 1), pb = estimate(yb, inv, 1);
		p[i] = low(pa, pb);
		s[i] = vmlsq_u32(low(ya, yb), p[i], dv);
	}
#pragma clang loop unroll(full)
	for (int i = 0; i < n; i++) {
		z[i] = vaddq_u32(s[i], NEXT(p[i], i + 1 < n ? p[i + 1] : zero));
		e = vorrq_u32(e, vcgeq_u32(z[i], dv));
	}
	return vmaxvq_u32(e);
}

// Exact carries for any limbs: p points to the last one, z to the first one,
// which takes the last carry.
INLINE void ripple(uint32_t *p, const uint32_t *z) {
#pragma clang loop unroll(disable) vectorize(disable)
	do {
		uint32_t c = *p / D;
		*p -= c * D;
		p[-1] += c;
	} while (--p != z);
}

// The digits of four limbs: 0, 1, 3 and 4 as bytes in the result, 2 in d2.
INLINE uint8x16_t split5(uint32x4_t v, uint32x4_t m0, uint32x4_t m1, uint32x4_t *d2) {
	uint32x4_t a = vshrq_n_u32(vreinterpretq_u32_s32(vqdmulhq_laneq_s32(vreinterpretq_s32_u32(v), vreinterpretq_s32_u32(m0), 2)), 11);
	uint32x4_t b = vmlsq_laneq_u32(v, a, m0, 3);                                                       // digits 3 4
	uint32x4_t a1 = vreinterpretq_u32_s32(vqdmulhq_laneq_s32(vreinterpretq_s32_u32(a), vreinterpretq_s32_u32(m1), 0)); // digits 0 1
	*d2 = vmlsq_laneq_u32(a, a1, m1, 1);
	int16x8_t c = vreinterpretq_s16_u32(vsliq_n_u32(a1, b, 16));
	int16x8_t q = vqdmulhq_laneq_s16(c, vreinterpretq_s16_u32(m1), 4);
	int16x8_t r = vmlsq_laneq_s16(c, q, vreinterpretq_s16_u32(m1), 2);
	return vreinterpretq_u8_s16(vsliq_n_s16(q, r, 8));
}

// Digit k of limb i in two registers of split5 results and one with the
// digits 2 as 16-bit numbers.
#define E(i, k) (4 * (i) + (k) - ((k) > 2))
#define DIGITS(i) E(i, 0), E(i, 1), 32 + 2 * (i), E(i, 3), E(i, 4)

// Number of leading '1' characters; some other byte must follow in c.
INLINE long ones(const uint8_t *c) {
	long r = 0;
	for (;;) {
		uint8x8_t m = vshrn_n_u16(vreinterpretq_u16_u8(vceqq_u8(vld1q_u8(c + r), vdupq_n_u8('1'))), 4);
		uint64_t other = ~vget_lane_u64(vreinterpret_u64_u8(m), 0);
		if (other)
			return r + (__builtin_ctzll(other) >> 2);
		r += 16;
	}
}

// Number of leading zero bytes of n bytes.
INLINE long zeros(const uint8_t *s, long n) {
	long r = 0;
	do {
		uint64_t w = *(const uint64_t *)(s + r);
		if (w)
			return r + (__builtin_ctzll(w) >> 3);
		r += 8;
	} while (r < n);
	return r;
}
