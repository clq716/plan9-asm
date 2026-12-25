// Centred binomial sampling with eta = 2 (FIPS 203, Algorithm 8): every four
// bits x of the input give the coefficient x0 + x1 - x2 - x3 mod q = 3329.
#include <arm_neon.h>

// low and high bytes of the coefficient for x = 0..15
static const uint8_t table[2][16] = {
	{0, 1, 1, 2, 0, 0, 0, 1, 0, 0, 0, 1, 0xff, 0, 0, 0},
	{0, 0, 0, 0, 13, 0, 0, 0, 13, 0, 0, 0, 12, 13, 13, 0},
};

void cbd2_neon(uint8_t *restrict f, const uint8_t *restrict buf)
{
	const uint8x16_t lo = vld1q_u8(table[0]), hi = vld1q_u8(table[1]), mask = vdupq_n_u8(15);
	const uint8_t *end = buf + 128;
#pragma clang loop unroll(disable)
	do {
#pragma clang loop unroll(full)
		for (int i = 0; i < 2; i++) {
			uint8x16_t b = vld1q_u8(buf + 16 * i);
			uint8x16_t x = vandq_u8(b, mask), y = vshrq_n_u8(b, 4);
			uint8x16_t u = vzip1q_u8(x, y), v = vzip2q_u8(x, y);
			vst2q_u8(f + 64 * i, ((uint8x16x2_t){{vqtbl1q_u8(lo, u), vqtbl1q_u8(hi, u)}}));
			vst2q_u8(f + 64 * i + 32, ((uint8x16x2_t){{vqtbl1q_u8(lo, v), vqtbl1q_u8(hi, v)}}));
		}
		buf += 32;
		f += 128;
	} while (buf != end);
}
