// dst = dst + src or dst = dst - src modulo q = 3329, 256 coefficients in [0, q).
#include <arm_neon.h>

void poly_neon(uint16_t *restrict dst, const uint16_t *src)
{
	const uint16x8_t q = vdupq_n_u16(3329);
	const uint16_t *end = dst + 256;
#pragma clang loop unroll(disable)
	do {
		uint16x8_t a[8], b[8];
#pragma clang loop unroll(full)
		for (int i = 0; i < 8; i++) {
			a[i] = vld1q_u16(dst + 8 * i);
			b[i] = vld1q_u16(src + 8 * i);
		}
#pragma clang loop unroll(full)
		for (int i = 0; i < 8; i++) {
#ifdef SUB
			a[i] = vsubq_u16(a[i], b[i]); // -q < a < q
			a[i] = vminq_u16(a[i], vaddq_u16(a[i], q));
#else
			a[i] = vaddq_u16(a[i], b[i]); // 0 <= a < 2q
			a[i] = vminq_u16(a[i], vsubq_u16(a[i], q));
#endif
		}
#pragma clang loop unroll(full)
		for (int i = 0; i < 8; i++)
			vst1q_u16(dst + 8 * i, a[i]);
		dst += 64;
		src += 64;
	} while (dst != end);
}
