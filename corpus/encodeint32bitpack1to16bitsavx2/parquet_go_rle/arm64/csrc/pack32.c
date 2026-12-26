#include "rows.h"

static const row rows[17] __attribute__((aligned(16))) = {
	{{0}}, NARROW(1), NARROW(2), NARROW(3), NARROW(4), NARROW(5), NARROW(6), NARROW(7), NARROW(8),
	WIDE(9), WIDE(10), WIDE(11), WIDE(12), WIDE(13), WIDE(14), WIDE(15), WIDE(16),
};

#define LD(p) vreinterpretq_u8_u32(vld1q_u32(p))
#define UZP16(x, y) vreinterpretq_u8_u16(vuzp1q_u16(vreinterpretq_u16_u8(x), vreinterpretq_u16_u8(y)))
#define ZIP1(x, y) vreinterpretq_u8_u64(vzip1q_u64(vreinterpretq_u64_u8(x), vreinterpretq_u64_u8(y)))
#define ZIP2(x, y) vreinterpretq_u8_u64(vzip2q_u64(vreinterpretq_u64_u8(x), vreinterpretq_u64_u8(y)))

// n groups of 8 values to w bytes each. Every group clears the bytes up to 16
// behind its start, like the original.
ALWAYS void groups(uint8_t *dst, const uint32_t *src, long n, unsigned long w)
{
	const row *r = rows + w;
	int8x16_t a = vld1q_s8(r->a), b = vld1q_s8(r->b), c = vld1q_s8(r->c);
	int8x16_t d = vld1q_s8(r->d), e = vld1q_s8(r->e), f = vld1q_s8(r->f);
	if (w <= 8) {
#define TWO(s) pack_bytes(vuzp1q_u8(UZP16(LD(s), LD(s + 4)), UZP16(LD(s + 8), LD(s + 12))), a, b, c, d, e)
#define TBLF(x) vqtbl1q_u8(x, vreinterpretq_u8_s8(f))
#ifndef FIXED
		NOUNROLL while (n > 4) {
			uint8x16_t x = TWO(src), y = TWO(src + 16);
			vst1q_u8(dst, TBLF(x));
			vst1q_u8(dst + 2 * w, TBLF(y));
			src += 32;
			dst += 4 * w;
			n -= 4;
		}
		if (n > 2)
#endif
		{
			vst1q_u8(dst, TBLF(TWO(src)));
			src += 16;
			dst += 2 * w;
			n -= 2;
		}
		uint8x16_t zero = vdupq_n_u8(0);
#ifndef FIXED
		if (n == 1) {
			uint8x16_t h = UZP16(LD(src), LD(src + 4));
			vst1q_u8(dst, pack_bytes(vuzp1q_u8(h, zero), a, b, c, d, e));
			return;
		}
#endif
		uint8x16_t x = TWO(src);
		vst1_u8(dst, vget_low_u8(x));
		vst1q_u8(dst + w, vextq_u8(x, zero, 8));
		return;
	}
	// four values in each half, around its middle
#define HALVES(s) SHL32(SHL16(SHL16(UZP16(LD(s), LD(s + 4)), a), b), c)
#define JOIN(x, y, l, h) \
	uint8x16_t l, h; \
	{ \
		uint8x16_t lo = ZIP1(x, y), hi = ZIP2(x, y); \
		lo = vorrq_u8(SHL64(lo, d), SHL64(hi, e)); \
		hi = SHL64(hi, f); \
		l = ZIP1(lo, hi); \
		h = ZIP2(lo, hi); \
	}
	NOUNROLL while (n >= 4) {
		uint8x16_t x0 = HALVES(src), x1 = HALVES(src + 8), x2 = HALVES(src + 16), x3 = HALVES(src + 24);
		JOIN(x0, x1, y0, y1)
		JOIN(x2, x3, y2, y3)
		vst1q_u8(dst, y0);
		vst1q_u8(dst + w, y1);
		vst1q_u8(dst + 2 * w, y2);
		vst1q_u8(dst + 3 * w, y3);
#ifdef FIXED
		return;
#endif
		src += 32;
		dst += 4 * w;
		n -= 4;
	}
	NOUNROLL while (n > 0) {
		uint8x16_t x = HALVES(src);
		JOIN(x, x, y0, y1)
		(void)y1;
		vst1q_u8(dst, y0);
		src += 8;
		dst += w;
		n--;
	}
}

#ifdef FIXED
void pack_block(uint8_t *dst, const uint32_t *src, unsigned long w)
{
	groups(dst, src, 4, w);
}
#else
long pack_groups(uint8_t *dst, long dn, const uint32_t *src, long n, unsigned long w)
{
	if (n > 0)
		groups(dst, src, n, w);
	return n * w;
}
#endif
