#include <arm_neon.h>

static inline uint64x2_t load(const uint8_t *p) { return vreinterpretq_u64_u8(vld1q_u8(p)); }

static inline void xor(uint64_t *s, uint64x2_t x) { vst1q_u64(s, veorq_u64(vld1q_u64(s), x)); }

/* Two lanes of the four states: two words from each input, 2x4 words out. */
static inline void two(uint64_t *s, const uint8_t *i0, const uint8_t *i1, const uint8_t *i2, const uint8_t *i3) {
	uint64x2_t a = load(i0), b = load(i1), c = load(i2), d = load(i3);
	xor(s, vzip1q_u64(a, b));
	xor(s + 2, vzip1q_u64(c, d));
	xor(s + 4, vzip2q_u64(a, b));
	xor(s + 6, vzip2q_u64(c, d));
}

/* Four lanes, with paired loads. */
static inline void four(uint64_t *s, const uint8_t *i0, const uint8_t *i1, const uint8_t *i2, const uint8_t *i3) {
	uint64x2_t a = load(i0), e = load(i0 + 16), b = load(i1), f = load(i1 + 16);
	uint64x2_t c = load(i2), g = load(i2 + 16), d = load(i3), h = load(i3 + 16);
	xor(s, vzip1q_u64(a, b));
	xor(s + 2, vzip1q_u64(c, d));
	xor(s + 4, vzip2q_u64(a, b));
	xor(s + 6, vzip2q_u64(c, d));
	xor(s + 8, vzip1q_u64(e, f));
	xor(s + 10, vzip1q_u64(g, h));
	xor(s + 12, vzip2q_u64(e, f));
	xor(s + 14, vzip2q_u64(g, h));
}

void xorin4_neon(uint64_t *s, const uint8_t *i0, const uint8_t *i1, const uint8_t *i2, const uint8_t *i3, long lanes) {
	if (lanes <= 0)
		return;
	long n = lanes - 4;
	for (; n >= 0; n -= 4) {
		four(s, i0, i1, i2, i3);
		s += 16;
		i0 += 32;
		i1 += 32;
		i2 += 32;
		i3 += 32;
	}
	if (n & 2) {
		two(s, i0, i1, i2, i3);
		s += 8;
		i0 += 16;
		i1 += 16;
		i2 += 16;
		i3 += 16;
	}
	if (n & 1) {
		xor(s, vreinterpretq_u64_u8(vcombine_u8(vld1_u8(i0), vld1_u8(i1))));
		xor(s + 2, vreinterpretq_u64_u8(vcombine_u8(vld1_u8(i2), vld1_u8(i3))));
	}
}
