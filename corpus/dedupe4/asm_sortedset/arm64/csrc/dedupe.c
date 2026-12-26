/* Drops every item equal to its predecessor; 4-byte items. The predecessor
 * comes from a register and a store covers at most the items already read, so
 * dst == src works. */
#include <arm_sve.h>
#include <stdint.h>

/* v: items; prev: vector whose last element precedes v (overwritten); p: valid items */
#define STEP(p, prev, v)                                  \
  {                                                       \
    svbool_t m = svcmpne(p, v, svsplice(end, prev, v));   \
    svst1(p, o + k, svcompact(m, v));                     \
    k += svcntp_b32(all, m);                              \
  }

long dedupe(uint8_t *dst, long dlen, const uint8_t *src, long n) {
  if (n == 0) return 0;
  const uint32_t *s = (const uint32_t *)src;
  uint32_t *o = (uint32_t *)dst;
  long k = 0, lanes = svcntw();
  svbool_t all = svptrue_b32(), end = svrev_b32(svptrue_pat_b32(SV_VL1));
  svuint32_t first = svdup_u32(*s);
  __asm__("" : "+w"(first)); /* loaded into a vector register, no detour over a general one */
  svuint32_t prev = svnot_x(all, first); /* the first item differs from it */
  n = (unsigned long)n / 4;
  for (; n >= 2 * lanes; n -= 2 * lanes) {
    svuint32_t a = svld1(all, s), b = svld1_vnum(all, s, 1);
    STEP(all, prev, a)
    STEP(all, a, b)
    prev = b;
    s += 2 * lanes;
  }
  svbool_t p = svwhilelt_b32(0L, n);
  while (svptest_first(all, p)) {
    svuint32_t v = svld1(p, s);
    STEP(p, prev, v)
    prev = v;
    s += lanes;
    n -= lanes;
    p = svwhilelt_b32(0L, n);
  }
  return k * 4;
}
