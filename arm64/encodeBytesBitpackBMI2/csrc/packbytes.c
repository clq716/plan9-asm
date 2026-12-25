#include "rows.h"

static const row rows[9] __attribute__((aligned(16))) = {
	{{0}}, NARROW(1), NARROW(2), NARROW(3), NARROW(4), NARROW(5), NARROW(6), NARROW(7), NARROW(8),
};

// Each of the n words becomes w bytes. The last one clears the bytes up to 8
// behind its start, like the original; nothing is written after that.
long pack_words(uint8_t *dst, long dn, const uint8_t *src, long n, unsigned long w)
{
	const row *r = rows + w;
	int8x16_t a = vld1q_s8(r->a), b = vld1q_s8(r->b), c = vld1q_s8(r->c), d = vld1q_s8(r->d), e = vld1q_s8(r->e);
	uint8x16_t f = vreinterpretq_u8_s8(vld1q_s8(r->f));
	const uint8_t *end = src + 8 * n;
	uint8_t *last = dst + n * w - w + 8; // end of the memory that may be written
#define TWO(s) pack_bytes(vld1q_u8(s), a, b, c, d, e)
	NOUNROLL while (last - dst >= (long)(6 * w + 16)) {
		uint8x16_t x0 = TWO(src), x1 = TWO(src + 16), x2 = TWO(src + 32), x3 = TWO(src + 48);
		vst1q_u8(dst, vqtbl1q_u8(x0, f));
		vst1q_u8(dst + 2 * w, vqtbl1q_u8(x1, f));
		vst1q_u8(dst + 4 * w, vqtbl1q_u8(x2, f));
		vst1q_u8(dst + 6 * w, vqtbl1q_u8(x3, f));
		src += 64;
		dst += 8 * w;
	}
	NOUNROLL while (end - src >= 16) {
		uint8x16_t x = TWO(src);
		vst1_u8(dst, vget_low_u8(x));
		vst1q_lane_u64((uint64_t *)(dst + w), vreinterpretq_u64_u8(x), 1);
		src += 16;
		dst += 2 * w;
	}
	if (src != end) {
		uint8x16_t x = pack_bytes(vcombine_u8(vld1_u8(src), vdup_n_u8(0)), a, b, c, d, e);
		vst1_u8(dst, vget_low_u8(x));
	}
	return n * w;
}
