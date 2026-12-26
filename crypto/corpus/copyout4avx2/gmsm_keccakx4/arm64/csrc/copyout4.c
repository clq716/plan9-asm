#include <arm_neon.h>

/* Two lanes of the four states: 2x4 words in, two words for each output. */
static inline void two(const uint64_t *s, uint8_t *o0, uint8_t *o1, uint8_t *o2, uint8_t *o3) {
	uint64x2_t a01 = vld1q_u64(s), a23 = vld1q_u64(s + 2);
	uint64x2_t b01 = vld1q_u64(s + 4), b23 = vld1q_u64(s + 6);
	__asm__("" : "+w"(a01), "+w"(a23)); /* otherwise clang uses the slow LD4 */
	vst1q_u8(o0, vreinterpretq_u8_u64(vzip1q_u64(a01, b01)));
	vst1q_u8(o1, vreinterpretq_u8_u64(vzip2q_u64(a01, b01)));
	vst1q_u8(o2, vreinterpretq_u8_u64(vzip1q_u64(a23, b23)));
	vst1q_u8(o3, vreinterpretq_u8_u64(vzip2q_u64(a23, b23)));
}

/* Four lanes, with paired stores. */
static inline void four(const uint64_t *s, uint8_t *o0, uint8_t *o1, uint8_t *o2, uint8_t *o3) {
	uint64x2_t a01 = vld1q_u64(s), a23 = vld1q_u64(s + 2), b01 = vld1q_u64(s + 4), b23 = vld1q_u64(s + 6);
	uint64x2_t c01 = vld1q_u64(s + 8), c23 = vld1q_u64(s + 10), d01 = vld1q_u64(s + 12), d23 = vld1q_u64(s + 14);
	__asm__("" : "+w"(a01), "+w"(a23), "+w"(c01), "+w"(c23));
	vst1q_u8(o0, vreinterpretq_u8_u64(vzip1q_u64(a01, b01)));
	vst1q_u8(o0+16, vreinterpretq_u8_u64(vzip1q_u64(c01, d01)));
	vst1q_u8(o1, vreinterpretq_u8_u64(vzip2q_u64(a01, b01)));
	vst1q_u8(o1+16, vreinterpretq_u8_u64(vzip2q_u64(c01, d01)));
	vst1q_u8(o2, vreinterpretq_u8_u64(vzip1q_u64(a23, b23)));
	vst1q_u8(o2+16, vreinterpretq_u8_u64(vzip1q_u64(c23, d23)));
	vst1q_u8(o3, vreinterpretq_u8_u64(vzip2q_u64(a23, b23)));
	vst1q_u8(o3+16, vreinterpretq_u8_u64(vzip2q_u64(c23, d23)));
}

void copyout4_neon(const uint64_t *s, uint8_t *o0, uint8_t *o1, uint8_t *o2, uint8_t *o3, long lanes) {
	if (lanes <= 0)
		return;
	long n = lanes - 4;
	for (; n >= 0; n -= 4) {
		four(s, o0, o1, o2, o3);
		s += 16;
		o0 += 32;
		o1 += 32;
		o2 += 32;
		o3 += 32;
	}
	if (n & 2) {
		two(s, o0, o1, o2, o3);
		s += 8;
		o0 += 16;
		o1 += 16;
		o2 += 16;
		o3 += 16;
	}
	if (n & 1) {
		uint64x2_t a01 = vld1q_u64(s), a23 = vld1q_u64(s + 2);
		vst1_u8(o0, vreinterpret_u8_u64(vget_low_u64(a01)));
		vst1q_lane_u64((uint64_t *)o1, a01, 1);
		vst1_u8(o2, vreinterpret_u8_u64(vget_low_u64(a23)));
		vst1q_lane_u64((uint64_t *)o3, a23, 1);
	}
}
