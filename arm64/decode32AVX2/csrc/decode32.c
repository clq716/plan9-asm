#include "digits.h"

// All constants in one table, so that the code needs a single address.
static const struct {
	uint8_t digit[80];
	uint8_t index[6][16];
	uint32_t mul[4];
	uint64_t p[10];
} K __attribute__((aligned(64))) = {
	{B58_DIGITS},
	{
		GROUPS(5, 10, 0),      // limbs 1 2 0
		GROUPS(0, 5, 10),      // limbs 3 4 5
		GROUPS(1, 11, 6),      // limbs 6 8 7
	},
	MULTIPLIERS,
	{B58_P10, B58_P20, B58_P30, B58_P40},
};

long decode32_neon(const uint8_t *s, long n, uint8_t *dst) {
	const __typeof__(K) *k = &K;
	__asm__("" : "+r"(k)); // keep the constants in memory
	uint8x16x4_t t0 = {{vld1q_u8(k->digit), vld1q_u8(k->digit + 16), vld1q_u8(k->digit + 32), vld1q_u8(k->digit + 48)}};
	uint8x16_t t1 = vld1q_u8(k->digit + 64);
	// 45 digits with leading zeros in windows that start at 0, 15 and 29
	uint8x16_t c0 = digits(vld1q_u8(s), t0, t1);
	uint8x16_t c1 = digits(vld1q_u8(s + n - 30), t0, t1);
	uint8x16_t c2 = digits(vld1q_u8(s + n - 16), t0, t1);
	if (vmaxvq_u8(vmaxq_u8(vmaxq_u8(c0, c1), c2)) > 57)
		return 1;
	uint8x16_t pad = vdupq_n_u8(45 - n);
	uint32x4_t m = vld1q_u32(k->mul);
	uint32x4_t a = limbs(c0, vsubq_u8(vld1q_u8(k->index[0]), pad), vsubq_u8(vld1q_u8(k->index[1]), pad), m);
	uint32x4_t b = limbs(c1, vld1q_u8(k->index[2]), vld1q_u8(k->index[3]), m);
	uint32x4_t c = limbs(c2, vld1q_u8(k->index[4]), vld1q_u8(k->index[5]), m);
	// ten digits per word
	uint64x2_t v12 = join(vget_low_u32(vtrn1q_u32(a, b)), vget_low_u32(vtrn2q_u32(a, b)), m);
	uint64x2_t v34 = join(vget_low_u32(vzip2q_u32(b, c)), vget_low_u32(c), m);
	u64 w[5];
	w[0] = vgetq_lane_u64(v34, 1);
	addrow(w, vgetq_lane_u64(v34, 0), k->p, 1);
	addrow(w, vgetq_lane_u64(v12, 1), k->p + 1, 2);
	addrow(w, vgetq_lane_u64(v12, 0), k->p + 3, 3);
	addrow(w, vgetq_lane_u32(a, 2), k->p + 6, 4);
	uint64_t *d = (uint64_t *)dst;
	d[0] = __builtin_bswap64(w[3]);
	d[1] = __builtin_bswap64(w[2]);
	d[2] = __builtin_bswap64(w[1]);
	d[3] = __builtin_bswap64(w[0]);
	return w[4] ? 2 : 0;
}
