#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// 16r + c -> 4c + r in every group of 64. ST2 does the second level of interleaving.
void detangle_neon(int16_t *p)
{
	const int16_t *end = p + 256;
#pragma clang loop unroll(disable)
	do {
		int16x8_t x[8];
		EACH(8) x[i] = vld1q_s16(p + 8 * i);
		EACH(2) {
			int16x8x2_t lo = {{vzip1q_s16(x[i], x[i + 4]), vzip1q_s16(x[i + 2], x[i + 6])}};
			int16x8x2_t hi = {{vzip2q_s16(x[i], x[i + 4]), vzip2q_s16(x[i + 2], x[i + 6])}};
			vst2q_s16(p + 32 * i, lo);
			vst2q_s16(p + 32 * i + 16, hi);
		}
		p += 64;
	} while (p != end);
}
