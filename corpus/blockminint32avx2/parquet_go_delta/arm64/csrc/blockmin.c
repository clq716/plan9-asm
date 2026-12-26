#include <arm_neon.h>
#include <stdint.h>

/* Smallest of 128 int32, four rounds of eight vectors. */
int32_t block_min(const int32_t *b) {
  int32x4_t m[8];
  for (int k = 0; k < 8; k++) m[k] = vld1q_s32(b + 4 * k);
#pragma clang loop unroll(full)
  for (int i = 32; i < 128; i += 32)
    for (int k = 0; k < 8; k++) m[k] = vminq_s32(m[k], vld1q_s32(b + i + 4 * k));
  for (int w = 4; w; w >>= 1)
    for (int k = 0; k < w; k++) m[k] = vminq_s32(m[k], m[k + w]);
  return vminvq_s32(m[0]);
}
