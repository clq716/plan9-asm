#include "enc.h"

// All constants in one table, so that the code needs a single address.
static const struct {
	uint8_t chars[64];
	uint8_t index[6][16];
	uint8_t iota[16];
	uint32_t m0[4], m1[4];
	double inv[2];
	uint32_t top[2];
	uint32_t enc[152];
} K __attribute__((aligned(64))) = {
	{B58_CHARS},
	{B58_INDEX64},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	MUL0,
	MUL1,
	{B58_INV, 0},
	{0, B58_ENC64_TOP},
	{B58_ENC64},
};

long encode64_neon(const uint8_t *src, uint8_t *dst) {
	const __typeof__(K) *k = &K;
	__asm__("" : "+r"(k)); // keep the constants in memory
	uint32x4_t in[4];
#pragma clang loop unroll(full)
	for (int i = 0; i < 4; i++)
		in[i] = vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(src + 16 * i)));
	uint32x4_t m0 = vld1q_u32(k->m0);
	float64x2_t inv = vld1q_f64(k->inv);
	uint32x4_t dv = vdupq_laneq_u32(m0, 1);

	// limbs: two unused lanes and limbs 0 (zero at first), 1; then 2-5, ...,
	// 14-17; the last sums could overflow and come in two parts
	const uint32_t *t = k->enc;
	quot q[5];
	q[0] = divide_hi(vmull_laneq_u32(vld1_u32(k->top), in[0], 0), inv, dv);
	q[1] = divide(column(in, t, 0, 3), column(in, t + 8, 0, 5), inv, dv);
	q[2] = divide(column(in, t + 20, 0, 6), vaddq_u64(column(in, t + 32, 0, 4), column(in, t + 32, 4, 8)), inv, dv);
	q[3] = divide(vaddq_u64(column(in, t + 48, 0, 4), column(in, t + 48, 4, 10)),
		vaddq_u64(column(in, t + 68, 0, 6), column(in, t + 68, 6, 12)), inv, dv);
	q[4] = divide(vaddq_u64(column(in, t + 92, 0, 8), column(in, t + 92, 8, 14)), column(in, t + 120, 0, 8), inv, dv);
	quot u = divide_hi(column(in, t + 120, 8, 16), inv, dv);
	q[4].qb = vaddq_u64(q[4].qb, u.qb);
	q[4].r = vaddq_u32(q[4].r, u.r);
	uint32x4_t z[5];
	if (__builtin_expect(limbs(z, q, 5, inv, dv) != 0, 0)) {
		uint32_t m[20];
		__asm__ volatile("");
#pragma clang loop unroll(full)
		for (int i = 0; i < 5; i++)
			vst1q_u32(m + 4 * i, z[i]);
		ripple(m + 19, m + 2);
#pragma clang loop unroll(full)
		for (int i = 0; i < 5; i++)
			z[i] = vld1q_u32(m + 4 * i);
	}

	// digits, in order, then characters
	uint32x4_t m1 = vld1q_u32(k->m1), d2[5];
	uint8x16_t e[5], c[6];
#pragma clang loop unroll(full)
	for (int i = 0; i < 5; i++)
		e[i] = split5(z[i], m0, m1, &d2[i]);
	uint8x16x4_t chars = {{vld1q_u8(k->chars), vld1q_u8(k->chars + 16), vld1q_u8(k->chars + 32), vld1q_u8(k->chars + 48)}};
	static const uint8_t from[6] = {B58_FROM64};
#pragma clang loop unroll(full)
	for (int i = 0; i < 6; i++) {
		int f = from[i];
		uint8x16x3_t r = {{e[f], e[f + 1], vreinterpretq_u8_u16(vuzp1q_u16(vreinterpretq_u16_u32(d2[f]), vreinterpretq_u16_u32(d2[f + 1])))}};
		c[i] = vqtbl4q_u8(chars, vqtbl3q_u8(r, vld1q_u8(k->index[i])));
	}

	// Drop leading zero digits, but keep one for each leading zero byte.
	uint32_t top = vgetq_lane_u32(z[0], 2); // below 2^14
	uint32_t first = vgetq_lane_u32(in[0], 0);
	long skip;
	if (__builtin_expect(top != 0, 1)) {
		skip = 2 + (top < 58 * 58) + (top < 58) - (__builtin_clz(first) >> 3);
	} else {
		// at least 5 leading zero digits: copy from a buffer
		uint8_t m[112];
		__asm__ volatile("");
#pragma clang loop unroll(full)
		for (int i = 0; i < 6; i++)
			vst1q_u8(m + 16 * i, c[i]);
		m[90] = 0;
		skip = ones(m) - zeros(src, 64);
#pragma clang loop unroll(disable) vectorize(disable)
		for (long i = 0; i < 90 - skip; i += 16)
			vst1q_u8(dst + i, vld1q_u8(m + skip + i));
		return 90 - skip;
	}
	vst1q_u8(dst, vqtbl2q_u8((uint8x16x2_t){{c[0], c[1]}}, vaddq_u8(vld1q_u8(k->iota), vdupq_n_u8(skip))));
#pragma clang loop unroll(full)
	for (int i = 1; i < 6; i++)
		vst1q_u8(dst + 16 * i - skip, c[i]);
	return 90 - skip;
}
