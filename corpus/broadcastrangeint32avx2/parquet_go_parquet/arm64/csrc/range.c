#include <arm_neon.h>
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>
#include <stdint.h>

/* d[i] = base + i, wrapping. */
void range32(uint32_t *d, long n, uint32_t base) {
  if (n >= 16) {
    uint32x4_t a = svget_neonq_u32(svindex_u32(base, 1)), b = vaddq_u32(a, vdupq_n_u32(4)), c = vaddq_u32(a, vdupq_n_u32(8)), e = vaddq_u32(b, vdupq_n_u32(8));
    uint32x4_t step = vdupq_n_u32(16);
    do {
      vst1q_u32(d, a), vst1q_u32(d + 4, b), vst1q_u32(d + 8, c), vst1q_u32(d + 12, e);
      a = vaddq_u32(a, step), b = vaddq_u32(b, step), c = vaddq_u32(c, step), e = vaddq_u32(e, step);
      base += 16;
      d += 16;
      n -= 16;
    } while (n >= 16);
  }
  long i = 0;
  svbool_t t = svptrue_b32(), p = svwhilelt_b32(i, n);
  while (svptest_first(t, p)) {
    svst1(p, d + i, svindex_u32(base + i, 1));
    i += svcntw();
    p = svwhilelt_b32(i, n);
  }
}
