#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// 256 values below 16 to 128 bytes, the first of each pair in the low nibble
void pack4(uint8_t *dst, const uint32_t *f)
{
	const uint32_t *end = f + 256;
#pragma clang loop unroll(disable)
	do {
		uint32x4_t x[16];
		uint16x8_t h[8];
		uint8x16_t b[4];
		EACH(16) x[i] = vld1q_u32(f + 4 * i);
		EACH(8) h[i] = vuzp1q_u16(vreinterpretq_u16_u32(x[2 * i]), vreinterpretq_u16_u32(x[2 * i + 1]));
		EACH(4) b[i] = vuzp1q_u8(vreinterpretq_u8_u16(h[2 * i]), vreinterpretq_u8_u16(h[2 * i + 1]));
		EACH(2) vst1q_u8(dst + 16 * i, vsliq_n_u8(vuzp1q_u8(b[2 * i], b[2 * i + 1]), vuzp2q_u8(b[2 * i], b[2 * i + 1]), 4));
		f += 64;
		dst += 32;
	} while (f != end);
}
