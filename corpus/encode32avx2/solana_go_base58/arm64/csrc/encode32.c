#include "enc.h"

// All constants in one table, so that the code needs a single address.
static const struct {
	uint8_t chars[64];
	uint8_t index[3][16];
	uint8_t iota[16];
	uint32_t m0[4], m1[4];
	double inv[2];
	uint32_t enc[40];
} K __attribute__((aligned(64))) = {
	{B58_CHARS},
	{
		{56, 57, 60, 58, 59, DIGITS(0), DIGITS(1), E(2, 0)},                  // limbs 0 to 3
		{E(2, 1), 36, E(2, 3), E(2, 4), DIGITS(3), DIGITS(4), E(5, 0), E(5, 1)},  // limbs 3 to 6
		{36 + 6, E(5, 3), E(5, 4), DIGITS(6), DIGITS(7), 255, 255, 255},      // limbs 6 to 8
	},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	MUL0,
	MUL1,
	{B58_INV},
	{B58_ENC32},
};

long encode32_neon(const uint8_t *src, uint8_t *dst) {
	const __typeof__(K) *k = &K;
	__asm__("" : "+r"(k)); // keep the constants in memory
	uint32x4_t in[2] = {vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(src))), vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(src + 16)))};
	const uint32_t *tab = k->enc;
	uint64x2_t x12 = column(in, tab, 0, 2);
	uint64x2_t x34 = column(in, tab + 4, 0, 4);
	uint64x2_t x56 = vaddq_u64(column(in, tab + 12, 0, 4), column(in, tab + 12, 4, 6));
	uint64x2_t x78 = vaddq_u64(column(in, tab + 24, 0, 4), column(in, tab + 24, 4, 8));

	uint32x4_t m0 = vld1q_u32(k->m0), m1 = vld1q_u32(k->m1);
	float64x2_t inv = vld1q_f64(k->inv);
	uint32x4_t dv = vdupq_laneq_u32(m0, 1);
	// limbs: three unused lanes and limb 0, then 1-4 and 5-8
	uint64x2_t z64 = vdupq_n_u64(0);
	quot q[3] = {{z64, z64, vdupq_n_u32(0)}, divide(x12, x34, inv, dv), divide(x56, x78, inv, dv)};
	uint32x4_t z[3];
	if (__builtin_expect(limbs(z, q, 3, inv, dv) != 0, 0)) {
		uint32_t m[12];
		__asm__ volatile("");
#pragma clang loop unroll(full)
		for (int i = 0; i < 3; i++)
			vst1q_u32(m + 4 * i, z[i]);
		ripple(m + 11, m + 3);
#pragma clang loop unroll(full)
		for (int i = 0; i < 3; i++)
			z[i] = vld1q_u32(m + 4 * i);
	}

	// digits, in order, then characters
	uint32x4_t d0, da, db;
	uint8x16x4_t e;
	uint8x16_t e0 = split5(z[0], m0, m1, &d0);
	e.val[0] = split5(z[1], m0, m1, &da);
	e.val[1] = split5(z[2], m0, m1, &db);
	e.val[2] = vreinterpretq_u8_u16(vuzp1q_u16(vreinterpretq_u16_u32(da), vreinterpretq_u16_u32(db)));
	e.val[3] = vreinterpretq_u8_u32(vzip2q_u32(vreinterpretq_u32_u8(e0), d0));
	uint8x16x4_t chars = {{vld1q_u8(k->chars), vld1q_u8(k->chars + 16), vld1q_u8(k->chars + 32), vld1q_u8(k->chars + 48)}};
	uint8x16_t c0 = vqtbl4q_u8(chars, vqtbl4q_u8(e, vld1q_u8(k->index[0])));
	uint8x16_t c1 = vqtbl4q_u8(chars, vqtbl4q_u8(e, vld1q_u8(k->index[1])));
	uint8x16_t c2 = vqtbl4q_u8(chars, vqtbl4q_u8(e, vld1q_u8(k->index[2])));

	// Drop leading zero digits, but keep one for each leading zero byte.
	uint32_t top = vgetq_lane_u32(z[0], 3);
	uint32_t first = vgetq_lane_u32(in[0], 0);
	long skip;
	if (__builtin_expect(top != 0, 1)) {
		skip = 1 + (top < 58 * 58 * 58) + (top < 58 * 58) + (top < 58) - (__builtin_clz(first) >> 3);
	} else {
		uint8_t c[48];
		__asm__ volatile("");
		vst1q_u8(c, c0);
		vst1q_u8(c + 16, c1);
		vst1q_u8(c + 32, c2);
		c[45] = 0;
		skip = ones(c) - zeros(src, 32);
	}
	vst1q_u8(dst, vqtbl2q_u8((uint8x16x2_t){{c0, c1}}, vaddq_u8(vld1q_u8(k->iota), vdupq_n_u8(skip))));
	vst1q_u8(dst + 16 - skip, c1);
	vst1q_u8(dst + 32 - skip, c2);
	return 45 - skip;
}
