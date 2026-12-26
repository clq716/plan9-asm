#include <arm_neon.h>
#include <stdint.h>

#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

// 4c + r -> 16r + c in every group of 64: two levels of even/odd separation
void tangle_neon(int16_t *p)
{
	const int16_t *end = p + 256;
#pragma clang loop unroll(disable)
	do {
		int16x8_t x[8];
		EACH(8) x[i] = vld1q_s16(p + 8 * i);
		int16x8_t e[4], o[4];
		EACH(8) __asm__("" : "+w"(x[i])); // LD4 and LD2, which clang would use, are slower
		EACH(4) e[i] = vuzp1q_s16(x[2 * i], x[2 * i + 1]);
		EACH(4) o[i] = vuzp2q_s16(x[2 * i], x[2 * i + 1]);
		EACH(2) vst1q_s16(p + 8 * i, vuzp1q_s16(e[2 * i], e[2 * i + 1]));
		EACH(2) vst1q_s16(p + 16 + 8 * i, vuzp1q_s16(o[2 * i], o[2 * i + 1]));
		EACH(2) vst1q_s16(p + 32 + 8 * i, vuzp2q_s16(e[2 * i], e[2 * i + 1]));
		EACH(2) vst1q_s16(p + 48 + 8 * i, vuzp2q_s16(o[2 * i], o[2 * i + 1]));
		p += 64;
	} while (p != end);
}
