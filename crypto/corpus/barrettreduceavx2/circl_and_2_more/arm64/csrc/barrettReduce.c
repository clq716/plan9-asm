#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// x - floor(20159 x / 2^26) q, q = 3329. SQDMULH doubles the product, so 2^16 of 2^27
// are gone and 2^11 are left; both steps round down.
void barrettReduce_neon(int16_t *p)
{
	const int16x8_t c = {3329, 20159};
	const int16_t *end = p + 256;
#pragma clang loop unroll(disable)
	do {
		int16x8_t x[8];
		EACH(8) x[i] = vld1q_s16(p + 8 * i);
		EACH(8) {
			int16x8_t k = vshrq_n_s16(vqdmulhq_laneq_s16(x[i], c, 1), 11);
			x[i] = vmlsq_laneq_s16(x[i], k, c, 0);
		}
		EACH(8) vst1q_s16(p + 8 * i, x[i]);
		p += 64;
	} while (p != end);
}
