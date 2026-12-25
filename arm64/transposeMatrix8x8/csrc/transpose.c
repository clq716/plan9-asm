#include <arm_neon.h>

/* Transposes the 4x4 matrix with the rows r[0..3]. */
static inline void t4(uint32x4_t r[4]) {
  uint64x2_t a = vreinterpretq_u64_u32(vzip1q_u32(r[0], r[1]));
  uint64x2_t b = vreinterpretq_u64_u32(vzip2q_u32(r[0], r[1]));
  uint64x2_t c = vreinterpretq_u64_u32(vzip1q_u32(r[2], r[3]));
  uint64x2_t d = vreinterpretq_u64_u32(vzip2q_u32(r[2], r[3]));
  r[0] = vreinterpretq_u32_u64(vzip1q_u64(a, c));
  r[1] = vreinterpretq_u32_u64(vzip2q_u64(a, c));
  r[2] = vreinterpretq_u32_u64(vzip1q_u64(b, d));
  r[3] = vreinterpretq_u32_u64(vzip2q_u64(b, d));
}

/* The four quadrants are transposed, and the upper right one changes places
   with the lower left one. */
void transpose8x8(uint32_t *const *m) {
  uint32_t *p[8];
  uint32x4_t l[8], r[8];
#pragma clang loop unroll(full)
  for (int i = 0; i < 8; i++) {
    p[i] = m[i];
    l[i] = vld1q_u32(p[i]);
    r[i] = vld1q_u32(p[i] + 4);
  }
  t4(l);
  t4(l + 4);
  t4(r);
  t4(r + 4);
#pragma clang loop unroll(full)
  for (int i = 0; i < 4; i++) {
    vst1q_u32(p[i], l[i]);
    vst1q_u32(p[i] + 4, l[i + 4]);
  }
#pragma clang loop unroll(full)
  for (int i = 0; i < 4; i++) {
    vst1q_u32(p[i + 4], r[i]);
    vst1q_u32(p[i + 4] + 4, r[i + 4]);
  }
}
