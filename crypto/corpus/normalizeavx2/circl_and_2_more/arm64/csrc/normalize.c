#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// x mod q in [0, q), q = 3329. The quotient round(10 x / 2^15) is off by less than 1/6 + 1/2,
// so the remainder is in (-q, q). As an unsigned number, a negative r is larger than r + q.
void normalize_neon(int16_t *p)
{
	const int16x8_t c = {3329, 10};
	const uint16x8_t q = vdupq_n_u16(3329);
	const int16_t *end = p + 256;
#pragma clang loop unroll(disable)
	do {
		int16x8_t x[8];
		EACH(8) x[i] = vld1q_s16(p + 8 * i);
		EACH(8) x[i] = vmlsq_laneq_s16(x[i], vqrdmulhq_laneq_s16(x[i], c, 1), c, 0);
		EACH(8) {
			uint16x8_t r = vreinterpretq_u16_s16(x[i]);
			vst1q_s16(p + 8 * i, vreinterpretq_s16_u16(vminq_u16(r, vaddq_u16(r, q))));
		}
		p += 64;
	} while (p != end);
}
