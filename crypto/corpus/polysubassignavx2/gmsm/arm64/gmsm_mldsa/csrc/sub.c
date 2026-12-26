#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define V 8
#define EACH _Pragma("clang loop unroll(full)") for (int i = 0; i < V; i++)

// dst = dst - src mod q for 256 values in [0, q): of r and r + q the smaller unsigned number is the reduced one.
void sub(uint32_t *dst, const uint32_t *src)
{
	const uint32x4_t q = vdupq_n_u32(Q);
	const uint32_t *end = src + 256;
	do {
		uint32x4_t x[V], y[V];
		EACH x[i] = vld1q_u32(dst + 4 * i);
		EACH y[i] = vld1q_u32(src + 4 * i);
		EACH x[i] = vsubq_u32(x[i], y[i]);
		EACH x[i] = vminq_u32(x[i], vaddq_u32(x[i], q));
		EACH vst1q_u32(dst + 4 * i, x[i]);
		dst += 4 * V;
		src += 4 * V;
	} while (src != end);
}
