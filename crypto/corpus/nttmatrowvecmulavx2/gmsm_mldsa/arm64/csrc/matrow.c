#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define QINV 58728449 // q^-1 mod 2^32
#define BLOCK 512     // BLOCK * (q-1)^2 < q * 2^32

// dst[i] = sum of vec[j][i] * row[j][i] over j < len, divided by 2^32, mod q.
//
// The products are summed in 64 bits. Before a block of BLOCK terms the sum S is below q*2^32,
// after it below 2q*2^32, and one conditional subtraction of q*2^32 restores the bound (not
// needed after a first block). With k = S/q mod 2^32 the result is (S - kq) / 2^32, which lies in
// (-q, q), plus q if negative.

static inline uint64x2_t fold(uint64x2_t s)
{
	uint32x4_t u = vreinterpretq_u32_u64(s);
	return vreinterpretq_u64_u32(vminq_u32(u, vsubq_u32(u, vreinterpretq_u32_u64(vdupq_n_u64((uint64_t)Q << 32)))));
}

static inline uint32x4_t reduce(uint64x2_t l, uint64x2_t h)
{
	uint32x4_t lo = vuzp1q_u32(vreinterpretq_u32_u64(l), vreinterpretq_u32_u64(h));
	uint32x4_t k = vmulq_n_u32(lo, QINV);
	l = vmlsl_u32(l, vget_low_u32(k), vdup_n_u32(Q));
	h = vmlsl_high_u32(h, k, vdupq_n_u32(Q));
	uint32x4_t r = vuzp2q_u32(vreinterpretq_u32_u64(l), vreinterpretq_u32_u64(h));
	return vminq_u32(r, vaddq_u32(r, vdupq_n_u32(Q)));
}

void matrow(uint32_t *dst, const uint32_t *vec, const uint32_t *row, long len)
{
	if (len <= 0)
		return;
	const uint32_t *end = vec + 256;
	do {
		const uint32_t *a = vec, *b = row;
		uint64x2_t l[V], h[V];
#pragma clang loop unroll(full)
		for (int i = 0; i < V; i++)
			l[i] = h[i] = vdupq_n_u64(0);
		long rest = len;
		for (;;) {
			long m = rest < BLOCK ? rest : BLOCK;
			rest -= m;
#pragma clang loop unroll(disable)
			do {
				uint32x4_t x[V], y[V];
#pragma clang loop unroll(full)
				for (int i = 0; i < V; i++)
					x[i] = vld1q_u32(a + 4 * i);
#pragma clang loop unroll(full)
				for (int i = 0; i < V; i++)
					y[i] = vld1q_u32(b + 4 * i);
#pragma clang loop unroll(full)
				for (int i = 0; i < V; i++) {
					l[i] = vmlal_u32(l[i], vget_low_u32(x[i]), vget_low_u32(y[i]));
					h[i] = vmlal_high_u32(h[i], x[i], y[i]);
				}
				a += 256;
				b += 256;
			} while (--m);
			if (__builtin_expect(len <= BLOCK, 1))
				break;
#pragma clang loop unroll(full)
			for (int i = 0; i < V; i++) {
				l[i] = fold(l[i]);
				h[i] = fold(h[i]);
			}
			if (!rest)
				break;
		}
#pragma clang loop unroll(full)
		for (int i = 0; i < V; i++)
			vst1q_u32(dst + 4 * i, reduce(l[i], h[i]));
		vec += 4 * V;
		row += 4 * V;
		dst += 4 * V;
	} while (vec != end);
}
