#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define V 8
#define EACH _Pragma("clang loop unroll(full)") for (int i = 0; i < V; i++)

// max of min(a, q - a) over 256 values in [0, q)
uint32_t norm(const uint32_t *a)
{
	const uint32x4_t q = vdupq_n_u32(Q);
	const uint32_t *end = a + 256;
	uint32x4_t m[V], x[V];
	EACH m[i] = vdupq_n_u32(0);
	do {
		EACH x[i] = vld1q_u32(a + 4 * i);
		EACH x[i] = vminq_u32(x[i], vsubq_u32(q, x[i]));
		EACH m[i] = vmaxq_u32(m[i], x[i]);
		a += 4 * V;
	} while (a != end);
	for (int n = V / 2; n; n /= 2)
#pragma clang loop unroll(full)
		for (int i = 0; i < n; i++)
			m[i] = vmaxq_u32(m[i], m[i + n]);
	return vmaxvq_u32(m[0]);
}
