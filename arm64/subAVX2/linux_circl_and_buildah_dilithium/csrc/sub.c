#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// p = a + (2q - b) modulo 2^32
void sub_neon(uint32_t *p, const uint32_t *a, const uint32_t *b)
{
	const uint32x4_t q2 = vdupq_n_u32(2 * 8380417);
	const uint32_t *end = a + 256;
#pragma clang loop unroll(disable)
	do {
		uint32x4_t va[8];
		uint32x4_t vb[8];
		EACH(8) va[i] = vld1q_u32(a + 4 * i);
		EACH(8) vb[i] = vld1q_u32(b + 4 * i);
		EACH(8) vst1q_u32(p + 4 * i, vaddq_u32(va[i], vsubq_u32(q2, vb[i])));
		p += 32;
		a += 32;
		b += 32;
	} while (a != end);
}
