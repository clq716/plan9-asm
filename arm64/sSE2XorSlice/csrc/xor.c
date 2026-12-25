#include <arm_neon.h>
#include <stdint.h>

/* out[i] ^= in[i] for the whole 16-byte blocks of in. The caller handles the
 * last n % 16 bytes itself, so they must stay as they are. */
#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                             \
  {                                                                                          \
    uint8x16_t r[N];                                                                         \
    UNROLL for (int j = 0; j < N; j++) r[j] = veorq_u8(vld1q_u8(a + 16 * j), vld1q_u8(d + 16 * j)); \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(d + 16 * j, r[j]);                           \
    a += 16 * N, d += 16 * N;                                                                \
  }

void xor_slice(const uint8_t *a, long n, uint8_t *d, long dn) {
  while (n >= 128) {
    BLOCK(8)
    n -= 128;
  }
  if (n & 64) BLOCK(4)
  if (n & 32) BLOCK(2)
  if (n & 16) BLOCK(1)
}
