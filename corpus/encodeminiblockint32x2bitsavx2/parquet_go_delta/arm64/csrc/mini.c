#include <arm_neon.h>
#include <stdint.h>

#ifndef T
#define T 32
#endif

// 4 values of 32 bits; of 64-bit values only the low halves are needed
static inline uint32x4_t get(const uint32_t *s, int i)
{
#if T == 64
	return vuzp1q_u32(vld1q_u32(s + 8 * i), vld1q_u32(s + 8 * i + 4));
#else
	return vld1q_u32(s + 4 * i);
#endif
}

#define SLI vsliq_n_u32

// Lane j collects bit 0 of the values j, j+4, ..., j+28 at distance 4.
void pack_1bit(uint32_t *dst, const uint32_t *s)
{
	uint32x4_t a = SLI(SLI(get(s, 0), get(s, 1), 4), SLI(get(s, 2), get(s, 3), 4), 8);
	uint32x4_t b = SLI(SLI(get(s, 4), get(s, 5), 4), SLI(get(s, 6), get(s, 7), 4), 8);
	static const int32_t k[4] = {0, 1, 2, 3};
	uint32x4_t x = vandq_u32(SLI(a, b, 16), vreinterpretq_u32_u8(vdupq_n_u8(0x11)));
	*dst = vaddvq_u32(vshlq_u32(x, vld1q_s32(k)));
}

// Lane j of a collects the values j, j+4, j+8, j+12, one per byte.
void pack_2bits(uint8_t *dst, const uint32_t *s)
{
	uint32x4_t a = SLI(SLI(get(s, 0), get(s, 1), 8), SLI(get(s, 2), get(s, 3), 8), 16);
	uint32x4_t b = SLI(SLI(get(s, 4), get(s, 5), 8), SLI(get(s, 6), get(s, 7), 8), 16);
	static const int32_t k[4] = {0, 2, 4, 6};
	uint32x4_t m = vreinterpretq_u32_u8(vdupq_n_u8(3));
	a = vshlq_u32(vandq_u32(a, m), vld1q_s32(k));
	b = vshlq_u32(vandq_u32(b, m), vld1q_s32(k));
	a = vpaddq_u32(a, b);
	a = vpaddq_u32(a, a);
	vst1_u8(dst, vreinterpret_u8_u32(vget_low_u32(a)));
}

// All loads come before the first store, so dst may overlap src.
void copy_block(uint8_t *dst, const uint8_t *s)
{
	uint8x16_t x[T / 4];
#pragma clang loop unroll(full)
	for (int i = 0; i < T / 4; i++)
		x[i] = vld1q_u8(s + 16 * i);
#pragma clang loop unroll(full)
	for (int i = 0; i < T / 4; i++)
		vst1q_u8(dst + 16 * i, x[i]);
}
