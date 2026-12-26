#include <arm_neon.h>
#include <stdint.h>

#define Q 8380417
#define EACH(n) _Pragma("clang loop unroll(full)") for (int i = 0; i < n; i++)

#define N 4 // groups of eight values per pass

/* BITS is 18 or 20. Eight values take BITS bytes; the second load ends exactly
 * at the end of the group, so nothing behind the input is read. */
#define ETA (1 << (BITS - 1))
#define STEP (BITS - 16)

// value i of the lower and of the upper half starts at bit BITS*i or BITS*(i+4)
#define B0(i) (BITS * (i) / 8)
#define B1(i) (BITS * ((i) + 4) / 8 - STEP)
#define AT(b) (b), (b) + 1, (b) + 2, 255
static const uint8_t index0[16] = {AT(B0(0)), AT(B0(1)), AT(B0(2)), AT(B0(3))};
static const uint8_t index1[16] = {AT(B1(0)), AT(B1(1)), AT(B1(2)), AT(B1(3))};
static const int32_t shifts[4] = {0, -(BITS % 8), -(2 * BITS % 8), -(3 * BITS % 8)};

void unpack(const uint8_t *b, int32_t *f)
{
	const int32_t *end = f + 256;
	const uint8x16_t t0 = vld1q_u8(index0), t1 = vld1q_u8(index1);
	const int32x4_t sh = vld1q_s32(shifts);
	const uint32x4_t mask = vdupq_n_u32(2 * ETA - 1), eta = vdupq_n_u32(ETA), etaq = vdupq_n_u32(ETA + Q);
#pragma clang loop unroll(disable)
	do {
		uint32x4_t x[2 * N];
		EACH(N) x[2 * i] = vreinterpretq_u32_u8(vqtbl1q_u8(vld1q_u8(b + BITS * i), t0));
		EACH(N) x[2 * i + 1] = vreinterpretq_u32_u8(vqtbl1q_u8(vld1q_u8(b + BITS * i + STEP), t1));
		EACH(2 * N) x[i] = vandq_u32(vshlq_u32(x[i], sh), mask);
		// a negative difference is a huge unsigned number, then the one plus q is smaller
		EACH(2 * N) x[i] = vminq_u32(vsubq_u32(eta, x[i]), vsubq_u32(etaq, x[i]));
		EACH(2 * N) vst1q_s32(f + 4 * i, vreinterpretq_s32_u32(x[i]));
		b += N * BITS;
		f += 8 * N;
	} while (f != end);
}
