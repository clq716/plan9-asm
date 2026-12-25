// Shared by the base58 decoders: characters to digits to groups of five digits.
#include <arm_neon.h>
#include "base58_dec.h"

#define G4(a) (a), (a) + 1, (a) + 2, (a) + 3
#define Q4(a) (a) + 4, 128, 128, 128
#define NONE 128, 128, 128, 128
// Table indexes that put three groups of five digits into the lanes 0-2: the
// first four digits of the groups at a, b and c, then their last digits.
#define GROUPS(a, b, c) {G4(a), G4(b), G4(c), NONE}, {Q4(a), Q4(b), Q4(c), NONE}
#define MULTIPLIERS {58, 58 * 58 * 58, 656356768, 58 | 1 << 8}

// Characters to digits; an invalid character gives 255.
static inline uint8x16_t digits(uint8x16_t c, uint8x16x4_t t0, uint8x16_t t1) {
	uint8x16_t i = vsubq_u8(c, vdupq_n_u8('1'));
	uint8x16_t r = vqtbx4q_u8(vdupq_n_u8(255), t0, i);
	return vqtbx1q_u8(r, t1, vsubq_u8(i, vdupq_n_u8(64)));
}

// Three numbers d0*58^4 + d1*58^3 + d2*58^2 + d3*58 + d4. UDOT computes
// d0*58+d1 and d2*58+d3, mul holds MULTIPLIERS.
static inline uint32x4_t limbs(uint8x16_t d, uint8x16_t g, uint8x16_t q, uint32x4_t mul) {
	uint8x16_t w = vreinterpretq_u8_u32(vdupq_laneq_u32(mul, 3));
	uint8x16_t p = vqtbl1q_u8(d, g);
	uint32x4_t hi = vdotq_u32(vdupq_n_u32(0), p, w);
	uint32x4_t lo = vdotq_u32(vdupq_n_u32(0), p, vreinterpretq_u8_u32(vshlq_n_u32(vreinterpretq_u32_u8(w), 16)));
	uint32x4_t r = vreinterpretq_u32_u8(vqtbl1q_u8(d, q));
	r = vmlaq_laneq_u32(r, lo, mul, 0);
	__asm__("" : "+w"(r)); // otherwise clang computes hi*mul[1] first and adds r
	return vmlaq_laneq_u32(r, hi, mul, 1);
}

// hi*58^5 + lo in two lanes
static inline uint64x2_t join(uint32x2_t hi, uint32x2_t lo, uint32x4_t mul) {
	return vmlal_laneq_u32(vmovl_u32(lo), hi, mul, 2);
}

typedef unsigned long long u64;

// w[0..n] = w[0..n-1] + x*p[0..n-1], low halves in one carry chain, high
// halves in a second one.
static inline __attribute__((always_inline)) void addrow(u64 *w, u64 x, const uint64_t *p, int n) {
	u64 c = 0, h[8];
#pragma clang loop unroll(full)
	for (int i = 0; i < n; i++) {
		h[i] = (unsigned __int128)x * p[i] >> 64;
		w[i] = __builtin_addcll(w[i], x * p[i], c, &c);
	}
	u64 top = h[n - 1] + c;
	c = 0;
#pragma clang loop unroll(full)
	for (int i = 1; i < n; i++)
		w[i] = __builtin_addcll(w[i], h[i - 1], c, &c);
	w[n] = top + c;
}
