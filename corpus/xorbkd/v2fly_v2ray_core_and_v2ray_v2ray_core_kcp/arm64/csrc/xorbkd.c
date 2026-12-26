#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* x[i] ^= x[i-4] for i = n-1 down to 4: every byte is combined with the original
 * value of the one four places before it.
 *
 * Runs forward and carries the original previous word in a register, so nothing
 * is loaded twice. The word before the first one is taken as 0. */
#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                      \
  {                                                                                   \
    uint8x16_t v[N + 1], r[N];                                                        \
    v[0] = last;                                                                      \
    UNROLL for (int j = 0; j < N; j++) v[j + 1] = vld1q_u8(x + 16 * j);               \
    UNROLL for (int j = 0; j < N; j++) r[j] = veorq_u8(v[j + 1], vextq_u8(v[j], v[j + 1], 12)); \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(x + 16 * j, r[j]);                    \
    last = v[N];                                                                      \
    x += 16 * N, n -= 16 * N;                                                         \
  }

void xorbkd(uint8_t *x, long n) {
  uint8x16_t last = vdupq_n_u8(0);
  while (n >= 128) BLOCK(8)
  if (n >= 64) BLOCK(4)
  float32_t w = vgetq_lane_f32(vreinterpretq_f32_u8(last), 3);
  long i = 0;
  svbool_t p = svwhilelt_b8(i, n);
  while (svptest_first(svptrue_b8(), p)) {
    svuint8_t v = svld1(p, x + i);
    svuint8_t u = svreinterpret_u8(svinsr(svreinterpret_f32(v), w));
    w = svlastb(svptrue_b32(), svreinterpret_f32(v));
    svst1(p, x + i, sveor_x(svptrue_b8(), v, u));
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
}
