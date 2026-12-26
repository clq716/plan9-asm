#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* out[i] = off[i + 1] - off[i] for i < n; off has n + 1 elements. NEON blocks
 * of 16, which read 20 offsets, then at most three predicated vectors. */
void lengths_diff(uint32_t *out, long n, const uint32_t *off, long no) {
  long i = 0;
  if (n <= 0) return;
  if (n >= 19) {
    uint32x4_t a = vld1q_u32(off);
#pragma clang loop unroll(disable)
    for (; i + 19 <= n; i += 16) {
      const uint32_t *o = off + i;
      uint32x4_t b = vld1q_u32(o + 4), c = vld1q_u32(o + 8), d = vld1q_u32(o + 12), e = vld1q_u32(o + 16);
      vst1q_u32(out + i, vsubq_u32(vextq_u32(a, b, 1), a));
      vst1q_u32(out + i + 4, vsubq_u32(vextq_u32(b, c, 1), b));
      vst1q_u32(out + i + 8, vsubq_u32(vextq_u32(c, d, 1), c));
      vst1q_u32(out + i + 12, vsubq_u32(vextq_u32(d, e, 1), d));
      a = e;
    }
  }
  do { /* the blocks leave at least 3 elements */
    svbool_t p = svwhilelt_b32(i, n);
    svst1(p, out + i, svsub_x(p, svld1(p, off + i + 1), svld1(p, off + i)));
    i += svcntw();
  } while (i < n);
}
