#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// p = a - b modulo 2^16
void sub_neon(int16_t *p, const int16_t *a, const int16_t *b)
{
	const int16_t *end = a + 256;
#pragma clang loop unroll(disable)
	do {
		int16x8_t va[8];
		int16x8_t vb[8];
		EACH(8) va[i] = vld1q_s16(a + 8 * i);
		EACH(8) vb[i] = vld1q_s16(b + 8 * i);
		EACH(8) vst1q_s16(p + 8 * i, vsubq_s16(va[i], vb[i]));
		p += 64;
		a += 64;
		b += 64;
	} while (a != end);
}
