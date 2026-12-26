#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

#define N 4 // groups of eight values per pass

#define ETA (1 << 19)

/* Each value is shifted to its bit position within a byte of the packed stream
 * (0 or 4, plus 8 for every fourth value). Even a value of 23 bits then fits its lane,
 * except for bits that the format drops, and every output byte is the OR of at most
 * two lane bytes: of the lower value (first) and of the next one (second). Eight values
 * make 20 bytes. The first two come from the first value alone and the last two from
 * the last value; the tables make the sixteen between them. */
static const int32_t shift[4] = {0, 4, 0, 12};
#define A(k) (k)
#define B(k) (16 + (k))
static const uint8_t first[16] = {A(2), A(5), A(6), A(7), A(9), A(10), A(14), A(15), B(0), B(1), B(2), B(5), B(6), B(7), B(9), B(10)};
static const uint8_t second[16] = {A(4), 255, 255, A(8), 255, A(13), 255, 255, 255, 255, B(4), 255, 255, B(8), 255, B(13)};

void pack20(uint8_t *dst, const uint32_t *f)
{
	const uint32_t *end = f + 256;
	const uint8x16_t t0 = vld1q_u8(first), t1 = vld1q_u8(second);
	const int32x4_t s = vld1q_s32(shift);
	const uint32x4_t eta = vdupq_n_u32(ETA), etaq = vdupq_n_u32(ETA + Q);
#pragma clang loop unroll(disable)
	do {
		uint32x4_t x[2 * N];
		EACH(2 * N) x[i] = vld1q_u32(f + 4 * i);
		// a negative difference is a huge unsigned number, then the one plus q is smaller
		EACH(2 * N) x[i] = vminq_u32(vsubq_u32(eta, x[i]), vsubq_u32(etaq, x[i]));
		EACH(2 * N) x[i] = vshlq_u32(x[i], s);
		EACH(N) {
			uint8x16x2_t y = {{vreinterpretq_u8_u32(x[2 * i]), vreinterpretq_u8_u32(x[2 * i + 1])}};
			vst1q_lane_u16((uint16_t *)(dst + 20 * i), vreinterpretq_u16_u8(y.val[0]), 0);
			vst1q_u8(dst + 20 * i + 2, vorrq_u8(vqtbl2q_u8(y, t0), vqtbl2q_u8(y, t1)));
			vst1q_lane_u16((uint16_t *)(dst + 20 * i + 18), vreinterpretq_u16_u8(y.val[1]), 7);
		}
		f += 8 * N;
		dst += 20 * N;
	} while (f != end);
}
