#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* memset. Stores limit the long loop, so NEON pairs are enough there. */
void broadcast(uint8_t *d, long n, uint8_t v) {
  if (n >= 32) {
    uint8x16_t x = vdupq_n_u8(v);
    uint8_t *end = d + n;
#define PAIR(p) vst1q_u8(p, x), vst1q_u8((p) + 16, x)
    while (n > 64) {
      PAIR(d);
      PAIR(d + 32);
      d += 64;
      n -= 64;
    }
    /* 1 to 64 bytes are left, and at least 32 bytes end here */
    if (n > 32) PAIR(d);
    PAIR(end - 32);
    return;
  }
  long i = 0;
  svbool_t t = svptrue_b8(), p = svwhilelt_b8(i, n);
  while (svptest_first(t, p)) {
    svst1(p, d + i, svdup_u8(v));
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
}
