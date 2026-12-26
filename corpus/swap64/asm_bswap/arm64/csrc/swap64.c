#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Reverses the bytes of every 64-bit word of b in place; n is the length in
 * bytes, an incomplete last word is left alone. */
#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                \
  {                                                                             \
    uint8x16_t r[N];                                                            \
    UNROLL for (int j = 0; j < N; j++) r[j] = vrev64q_u8(vld1q_u8(b + 16 * j)); \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(b + 16 * j, r[j]);              \
    n -= 16 * N, b += 16 * N;                                                   \
  }

void swap64(uint8_t *b, long n) {
  while (n >= 128) BLOCK(8)
  if (n >= 64) BLOCK(4)
  uint64_t *w = (uint64_t *)b;
  n >>= 3;
  long i = 0;
  svbool_t p = svwhilelt_b64(i, n);
  while (svptest_first(svptrue_b64(), p)) {
    svst1(p, w + i, svrevb_x(p, svld1(p, w + i)));
    i += svcntd();
    p = svwhilelt_b64(i, n);
  }
}
