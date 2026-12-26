#include <arm_neon.h>

/* All input is loaded before the first store, so src and dst may overlap. */
void copy_results(const uint32_t *src, uint8_t *dst) {
  uint8x16_t v[16];
#pragma clang loop unroll(full)
  for (int i = 0; i < 16; i++) v[i] = vrev32q_u8(vld1q_u8((const uint8_t *)src + 16 * i));
#pragma clang loop unroll(full)
  for (int i = 0; i < 16; i++) vst1q_u8(dst + 16 * i, v[i]);
}
