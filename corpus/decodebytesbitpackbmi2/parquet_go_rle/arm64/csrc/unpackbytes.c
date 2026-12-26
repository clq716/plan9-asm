#include "rows.h"
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>

typedef struct { int8_t f[16], a[16], b[16], c[16], d[16], pad[16]; } unrow;

// the steps of pack_bytes in reverse; width 0 selects no source byte at all
#define UN(w) {TBLU(w), B8(32 - 4 * w, 0), B8(2 * w - 16, 16 - 2 * w), B4(w - 8, 8 - w), B2(w - 8, 0), {0}}
#define IDU(w, i) ((i) % 8 < (w) ? (i) % 8 + (i) / 8 * (w) : -128)
#define TBLU(w) {IDU(w, 0), IDU(w, 1), IDU(w, 2), IDU(w, 3), IDU(w, 4), IDU(w, 5), IDU(w, 6), IDU(w, 7), \
	IDU(w, 8), IDU(w, 9), IDU(w, 10), IDU(w, 11), IDU(w, 12), IDU(w, 13), IDU(w, 14), IDU(w, 15)}

static const unrow rows[9] __attribute__((aligned(16))) = {UN(0), UN(1), UN(2), UN(3), UN(4), UN(5), UN(6), UN(7), UN(8)};

void unpack_bytes(uint8_t *dst, long dn, const uint8_t *src, long sn, unsigned long count, unsigned long w)
{
	unsigned long n = count >> 3;
	const unrow *r = rows + w;
	uint8x16_t f = vreinterpretq_u8_s8(vld1q_s8(r->f));
	int8x16_t a = vld1q_s8(r->a), b = vld1q_s8(r->b), c = vld1q_s8(r->c), d = vld1q_s8(r->d);
	long left = n * w; // source bytes
#define SPREAD(x, f) SHL8(SHL16(SHL32(SHL64(vqtbl1q_u8(x, f), a), b), c), d)
	NOUNROLL while (left >= (long)(6 * w + 16)) {
		uint8x16_t x0 = vld1q_u8(src), x1 = vld1q_u8(src + 2 * w), x2 = vld1q_u8(src + 4 * w), x3 = vld1q_u8(src + 6 * w);
		x0 = SPREAD(x0, f);
		x1 = SPREAD(x1, f);
		x2 = SPREAD(x2, f);
		x3 = SPREAD(x3, f);
		vst1q_u8(dst, x0);
		vst1q_u8(dst + 16, x1);
		vst1q_u8(dst + 32, x2);
		vst1q_u8(dst + 48, x3);
		src += 8 * w;
		dst += 64;
		left -= 8 * w;
		n -= 8;
	}
	NOUNROLL while (left >= 16) {
		vst1q_u8(dst, SPREAD(vld1q_u8(src), f));
		src += 2 * w;
		dst += 16;
		left -= 2 * w;
		n -= 2;
	}
	if (w == 0) { // zeros, the rest as for any other width
		uint8x16_t zero = vdupq_n_u8(0);
		NOUNROLL for (; n >= 8; n -= 8, dst += 64) {
			vst1q_u8(dst, zero);
			vst1q_u8(dst + 16, zero);
			vst1q_u8(dst + 32, zero);
			vst1q_u8(dst + 48, zero);
		}
	}
	// at most 15 bytes are left, read exactly those
	uint8x16_t x = svget_neonq_u8(svld1_u8(svwhilelt_b8_s64(0, left), src));
	uint8x16_t step = vdupq_n_u8(2 * w);
	NOUNROLL while (n >= 2) {
		vst1q_u8(dst, SPREAD(x, f));
		f = vaddq_u8(f, step);
		dst += 16;
		n -= 2;
	}
	if (n)
		vst1_u8(dst, vget_low_u8(SPREAD(x, f)));
}
