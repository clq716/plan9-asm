#include <arm_neon.h>
#include <stdint.h>

/* Xors the 32-bit key into every word of p, for whole 16-byte blocks. */
#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                      \
  {                                                                                   \
    uint8x16_t r[N];                                                                  \
    UNROLL for (int j = 0; j < N; j++) r[j] = veorq_u8(vld1q_u8(p + 16 * j), k);      \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(p + 16 * j, r[j]);                    \
    p += 16 * N;                                                                      \
  }

void cipher_blocks(uint8_t *p, long n, uint32_t key) {
  uint8x16_t k = vreinterpretq_u8_u32(vdupq_n_u32(key));
  while (n >= 128) {
    BLOCK(8)
    n -= 128;
  }
  if (n & 64) BLOCK(4)
  if (n & 32) BLOCK(2)
  if (n & 16) BLOCK(1)
}
