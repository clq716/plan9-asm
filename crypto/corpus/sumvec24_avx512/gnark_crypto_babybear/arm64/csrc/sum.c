#include <arm_neon.h>
#include <stdint.h>

/* Pairwise widening sums in 3 accumulators; the result goes from the vector register
 * straight to memory. */
void sum24_neon(uint64_t *t, const uint32_t *a) {
  uint64x2_t x = vpaddlq_u32(vld1q_u32(a)), y = vpaddlq_u32(vld1q_u32(a + 4));
  uint64x2_t z = vpaddlq_u32(vld1q_u32(a + 8));
  x = vpadalq_u32(x, vld1q_u32(a + 12));
  y = vpadalq_u32(y, vld1q_u32(a + 16));
  z = vpadalq_u32(z, vld1q_u32(a + 20));
  __asm__("" : "+w"(x), "+w"(y), "+w"(z)); /* keeps clang from building one chain */
  vst1_u64(t, vreinterpret_u64_s64(vdup_n_s64(vaddvq_s64(vreinterpretq_s64_u64(vaddq_u64(vaddq_u64(x, y), z))))));
}
