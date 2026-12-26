#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// 256 values below 64 to 192 bytes, four values in three bytes, lowest bits first
void pack6(uint8_t *dst, const uint32_t *f)
{
	const uint32_t *end = f + 256;
	do {
		uint32x4_t x[16];
		uint16x8_t h[8];
		EACH(16) x[i] = vld1q_u32(f + 4 * i);
		EACH(8) h[i] = vuzp1q_u16(vreinterpretq_u16_u32(x[2 * i]), vreinterpretq_u16_u32(x[2 * i + 1]));
		uint8x16_t b[4];
		EACH(4) b[i] = vuzp1q_u8(vreinterpretq_u8_u16(h[2 * i]), vreinterpretq_u8_u16(h[2 * i + 1]));
		uint8x16_t e0 = vuzp1q_u8(b[0], b[1]), e1 = vuzp1q_u8(b[2], b[3]);
		uint8x16_t o0 = vuzp2q_u8(b[0], b[1]), o1 = vuzp2q_u8(b[2], b[3]);
		uint8x16_t v0 = vuzp1q_u8(e0, e1), v2 = vuzp2q_u8(e0, e1);
		uint8x16_t v1 = vuzp1q_u8(o0, o1), v3 = vuzp2q_u8(o0, o1);
		uint8x16x3_t r;
		r.val[0] = vsliq_n_u8(v0, v1, 6);
		r.val[1] = vsliq_n_u8(vshrq_n_u8(v1, 2), v2, 4);
		r.val[2] = vsliq_n_u8(vshrq_n_u8(v2, 4), v3, 2);
		vst3q_u8(dst, r);
		f += 64;
		dst += 48;
	} while (f != end);
}
