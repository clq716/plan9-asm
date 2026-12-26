#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define QINV 58728449 // q^-1 mod 2^32
#define EACH _Pragma("clang loop unroll(full)") for (int i = 0; i < V; i++)

// 256 Montgomery products a*b/2^32 mod q, for a, b in [0, q).
//
// h = round(2ab / 2^32), k = ab/q mod 2^32 (signed), so 2ab and 2kq agree modulo 2^32 and
// h - 2kq/2^32, rounded, is 2(ab - kq)/2^32 or that plus one (both roundings tie). Halving gives
// the exact quotient r with -q/2 < r < q/2 + q^2/2^32 < q. The smaller of r and r + q as
// unsigned numbers is the result.
// ACC adds the accumulator while halving, -q/2 < r < 2q, and subtracts q once more.
void mul(const int32_t *a, const int32_t *b, uint32_t *out)
{
	const int32x4_t q = vdupq_n_s32(Q), qinv = vdupq_n_s32(QINV);
	const uint32x4_t uq = vdupq_n_u32(Q);
	const int32_t *end = a + 256;
	do {
		int32x4_t x[V], y[V], h[V], r[V];
		uint32x4_t u[V];
		EACH x[i] = vld1q_s32(a + 4 * i);
		EACH y[i] = vld1q_s32(b + 4 * i);
		EACH h[i] = vqrdmulhq_s32(x[i], y[i]);
		EACH h[i] = vqrdmlshq_s32(h[i], vmulq_s32(vmulq_s32(x[i], y[i]), qinv), q);
#ifdef ACC
		EACH r[i] = vreinterpretq_s32_u32(vld1q_u32(out + 4 * i));
		EACH r[i] = vsraq_n_s32(r[i], h[i], 1);
#else
		EACH r[i] = vshrq_n_s32(h[i], 1);
#endif
		EACH u[i] = vreinterpretq_u32_s32(r[i]);
		EACH u[i] = vminq_u32(u[i], vaddq_u32(u[i], uq));
#ifdef ACC
		EACH u[i] = vminq_u32(u[i], vsubq_u32(u[i], uq));
#endif
		EACH vst1q_u32(out + 4 * i, u[i]);
		a += 4 * V;
		b += 4 * V;
		out += 4 * V;
	} while (a != end);
}
