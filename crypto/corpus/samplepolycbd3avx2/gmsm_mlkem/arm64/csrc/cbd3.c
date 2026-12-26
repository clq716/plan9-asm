// Centred binomial sampling with eta = 3 (FIPS 203, Algorithm 8): every six
// bits x of the input give the coefficient
// x0 + x1 + x2 - x3 - x4 - x5 = popcount(x ^ 0b111000) - 3 mod q = 3329.
#include <arm_neon.h>

#define T(o) {o, o + 1, o + 1, o + 2, o + 3, o + 4, o + 4, o + 5, o + 6, o + 7, o + 7, o + 8, o + 9, o + 10, o + 10, o + 11}
static const uint8_t table[4][16] = {
	// bytes b0 b1 b1 b2 of every group of three, from offset 0 or 4
	T(0), T(4),
	// low and high bytes of the coefficient for popcounts 0..6
	{0xfe, 0xff, 0, 0, 1, 2, 3},
	{12, 12, 13, 0, 0, 0, 0},
};

void cbd3_neon(uint8_t *restrict f, const uint8_t *restrict buf)
{
	const uint8x16_t first = vld1q_u8(table[0]), last = vld1q_u8(table[1]);
	const uint8x16_t lo = vld1q_u8(table[2]), hi = vld1q_u8(table[3]);
	const int16x8_t shift = vreinterpretq_s16_u32(vdupq_n_u32(0xfffe0002)); // 2, -2, ...
	const uint8_t *end = buf + 192;
#pragma clang loop unroll(disable)
	do {
#pragma clang loop unroll(full)
		for (int i = 0; i < 4; i++) {
			// read 48 bytes, not more
			uint8x16_t b = vqtbl1q_u8(vld1q_u8(buf + (i < 3 ? 12 * i : 32)), i < 3 ? first : last);
			// Six bits in every byte, in bits 2 to 7 or 0 to 5. The mask removes the others,
			// the second constant inverts the upper three.
			uint16x8_t x = vshlq_u16(vreinterpretq_u16_u8(b), shift);
			x = veorq_u16(vandq_u16(x, vdupq_n_u16(0x3ffc)), vdupq_n_u16(0x38e0));
			uint8x16_t c = vcntq_u8(vreinterpretq_u8_u16(x));
			vst2q_u8(f + 32 * i, ((uint8x16x2_t){{vqtbl1q_u8(lo, c), vqtbl1q_u8(hi, c)}}));
		}
		buf += 48;
		f += 128;
	} while (buf != end);
}
