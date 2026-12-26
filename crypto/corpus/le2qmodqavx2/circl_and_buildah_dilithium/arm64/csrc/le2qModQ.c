#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// x - q if x >= q, else x
void le2q_neon(uint32_t *p)
{
	const uint32x4_t q = vdupq_n_u32(8380417);
	const uint32_t *end = p + 256;
#pragma clang loop unroll(disable)
	do {
		uint32x4_t vp[8];
		EACH(8) vp[i] = vld1q_u32(p + 4 * i);
		EACH(8) vst1q_u32(p + 4 * i, vminq_u32(vp[i], vsubq_u32(vp[i], q)));
		p += 32;
	} while (p != end);
}
