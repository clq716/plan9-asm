#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

#define Q 8380417u

// 1 if min(x, q - x) >= bound for any of the 256 values x < q, else 0. That is the case for
// bound <= x <= q - bound, and as x - bound wraps around, one comparison per value suffices.
uint8_t exceeds_neon(const uint32_t *p, uint32_t bound)
{
	const uint32x4_t b = vdupq_n_u32(bound);
	const uint32_t *end = p + 256;
	const uint32_t limit = bound > Q / 2 ? 0 : Q + 1 - 2 * bound; // larger bounds are never reached
	uint32x4_t least[8];
	EACH(8) least[i] = vsubq_u32(vld1q_u32(p + 4 * i), b);
	p += 32;
#pragma clang loop unroll(disable)
	do {
		uint32x4_t v[8];
		EACH(8) v[i] = vld1q_u32(p + 4 * i);
		EACH(8) least[i] = vminq_u32(least[i], vsubq_u32(v[i], b));
		p += 32;
	} while (p != end);
	EACH(4) least[i] = vminq_u32(least[i], least[i + 4]);
	EACH(2) least[i] = vminq_u32(least[i], least[i + 2]);
	return vminvq_u32(vminq_u32(least[0], least[1])) < limit;
}
