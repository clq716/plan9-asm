#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// p = q * 2^13 modulo 2^32
void shift_neon(uint32_t *p, const uint32_t *q)
{
	const uint32_t *end = q + 256;
#pragma clang loop unroll(disable)
	do {
		uint32x4_t vq[8];
		EACH(8) vq[i] = vld1q_u32(q + 4 * i);
		EACH(8) vst1q_u32(p + 4 * i, vshlq_n_u32(vq[i], 13));
		p += 32;
		q += 32;
	} while (q != end);
}
