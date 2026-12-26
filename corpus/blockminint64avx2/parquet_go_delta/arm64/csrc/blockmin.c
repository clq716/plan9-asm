#include <arm_sve.h>
#include <stdint.h>

/* Smallest of 128 int64. NEON has no 64-bit integer minimum. Every SVE vector
   length up to 2048 bits divides the block into whole rounds of four vectors. */
int64_t block_min(const int64_t *b) {
  svbool_t t = svptrue_b64();
  svint64_t m0 = svld1_vnum(t, b, 0), m1 = svld1_vnum(t, b, 1), m2 = svld1_vnum(t, b, 2), m3 = svld1_vnum(t, b, 3);
  for (long i = 4 * svcntd(); i < 128; i += 4 * svcntd()) {
    m0 = svmin_x(t, m0, svld1_vnum(t, b + i, 0));
    m1 = svmin_x(t, m1, svld1_vnum(t, b + i, 1));
    m2 = svmin_x(t, m2, svld1_vnum(t, b + i, 2));
    m3 = svmin_x(t, m3, svld1_vnum(t, b + i, 3));
  }
  return svminv(t, svmin_x(t, svmin_x(t, m0, m1), svmin_x(t, m2, m3)));
}
