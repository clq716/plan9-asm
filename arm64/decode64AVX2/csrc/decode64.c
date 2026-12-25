#include "digits.h"

// All constants in one table, so that the code needs a single address.
static const struct {
	uint8_t digit[80];
	uint8_t index[6][16];
	uint32_t mul[4];
	uint64_t p[36];
} K __attribute__((aligned(64))) = {
	{B58_DIGITS},
	{
		GROUPS(0, 10, 5),      // limbs 0 2 1, 6 8 7 and 12 14 13
		GROUPS(5, 10, 0),      // limbs 4 5 3 and 10 11 9
		GROUPS(6, 11, 1),      // limbs 16 17 15
	},
	MULTIPLIERS,
	{B58_P10, B58_P20, B58_P30, B58_P40, B58_P50, B58_P60, B58_P70, B58_P80},
};

long decode64_neon(const uint8_t *s, long n, uint8_t *dst) {
	const __typeof__(K) *k = &K;
	__asm__("" : "+r"(k)); // keep the constants in memory
	uint8x16x4_t t0 = {{vld1q_u8(k->digit), vld1q_u8(k->digit + 16), vld1q_u8(k->digit + 32), vld1q_u8(k->digit + 48)}};
	uint8x16_t t1 = vld1q_u8(k->digit + 64);
	// 90 digits with leading zeros in windows that start at 0, 15, 30, 45, 60
	// and 74; the first one or two begin before s and are shifted instead
	long pad0 = 90 - n, pad1 = pad0 > 15 ? pad0 - 15 : 0;
	const uint8_t *e = s + n;
	uint8x16_t c0 = digits(vld1q_u8(s), t0, t1);
	uint8x16_t c1 = digits(vld1q_u8(e - 75 + pad1), t0, t1);
	uint8x16_t c2 = digits(vld1q_u8(e - 60), t0, t1);
	uint8x16_t c3 = digits(vld1q_u8(e - 45), t0, t1);
	uint8x16_t c4 = digits(vld1q_u8(e - 30), t0, t1);
	uint8x16_t c5 = digits(vld1q_u8(e - 16), t0, t1);
	if (vmaxvq_u8(vmaxq_u8(vmaxq_u8(vmaxq_u8(c0, c1), vmaxq_u8(c2, c3)), vmaxq_u8(c4, c5))) > 57)
		return 1;
	uint32x4_t m = vld1q_u32(k->mul);
	uint8x16_t g0 = vld1q_u8(k->index[0]), q0 = vld1q_u8(k->index[1]);
	uint8x16_t g1 = vld1q_u8(k->index[2]), q1 = vld1q_u8(k->index[3]);
	uint8x16_t p0 = vdupq_n_u8(pad0), p1 = vdupq_n_u8(pad1);
	uint32x4_t v0 = limbs(c0, vsubq_u8(g0, p0), vsubq_u8(q0, p0), m);
	uint32x4_t v1 = limbs(c1, vsubq_u8(g1, p1), vsubq_u8(q1, p1), m);
	uint32x4_t v2 = limbs(c2, g0, q0, m);
	uint32x4_t v3 = limbs(c3, g1, q1, m);
	uint32x4_t v4 = limbs(c4, g0, q0, m);
	uint32x4_t v5 = limbs(c5, vld1q_u8(k->index[4]), vld1q_u8(k->index[5]), m);
	// ten digits per word
	uint64x2_t l01 = join(vget_low_u32(v0), vget_low_u32(vzip2q_u32(v0, v1)), m);
	uint64x2_t l25 = join(vget_low_u32(vtrn1q_u32(v1, v3)), vget_low_u32(vtrn2q_u32(v1, v3)), m);
	uint64x2_t l34 = join(vget_low_u32(v2), vget_low_u32(vzip2q_u32(v2, v3)), m);
	uint64x2_t l67 = join(vget_low_u32(v4), vget_low_u32(vzip2q_u32(v4, v5)), m);
	uint64x2_t l8 = join(vget_low_u32(v5), vget_low_u32(vtrn2q_u32(v5, v5)), m);
	u64 w[9];
	w[0] = vgetq_lane_u64(l8, 0);
	addrow(w, vgetq_lane_u64(l67, 1), k->p, 1);
	addrow(w, vgetq_lane_u64(l67, 0), k->p + 1, 2);
	addrow(w, vgetq_lane_u64(l25, 1), k->p + 3, 3);
	addrow(w, vgetq_lane_u64(l34, 1), k->p + 6, 4);
	addrow(w, vgetq_lane_u64(l34, 0), k->p + 10, 5);
	addrow(w, vgetq_lane_u64(l25, 0), k->p + 15, 6);
	addrow(w, vgetq_lane_u64(l01, 1), k->p + 21, 7);
	addrow(w, vgetq_lane_u64(l01, 0), k->p + 28, 8);
	uint64_t *d = (uint64_t *)dst;
#pragma clang loop unroll(full) vectorize(disable)
	for (int i = 0; i < 8; i++)
		d[i] = __builtin_bswap64(w[7 - i]);
	return w[8] ? 2 : 0;
}
