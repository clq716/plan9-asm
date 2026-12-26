#include <arm_neon.h>
#include <stdint.h>

#define V 8
#define EACH _Pragma("clang loop unroll(full)") for (int i = 0; i < V; i++)

// max of |a| over 256 values. abs leaves INT_MIN negative, so the signed maximum ignores it.
uint32_t norm(const int32_t *a)
{
	const int32_t *end = a + 256;
	int32x4_t m[V], x[V];
	EACH m[i] = vdupq_n_s32(0);
	do {
		EACH x[i] = vld1q_s32(a + 4 * i);
		EACH m[i] = vmaxq_s32(m[i], vabsq_s32(x[i]));
		a += 4 * V;
	} while (a != end);
	for (int n = V / 2; n; n /= 2)
#pragma clang loop unroll(full)
		for (int i = 0; i < n; i++)
			m[i] = vmaxq_s32(m[i], m[i + n]);
	return vmaxvq_s32(m[0]);
}
