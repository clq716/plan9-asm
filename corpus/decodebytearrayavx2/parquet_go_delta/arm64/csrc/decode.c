#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Copies exactly n bytes forward. */
static inline __attribute__((always_inline)) void copy(uint8_t *d, const uint8_t *s, long n) {
#pragma clang loop unroll(disable)
  for (; n > 64; n -= 64, s += 64, d += 64) {
    uint8x16_t a = vld1q_u8(s), b = vld1q_u8(s + 16), c = vld1q_u8(s + 32), e = vld1q_u8(s + 48);
    vst1q_u8(d, a);
    vst1q_u8(d + 16, b);
    vst1q_u8(d + 32, c);
    vst1q_u8(d + 48, e);
  }
  long vl = svcntb();
  svbool_t p = svwhilelt_b8(0L, n), q = svwhilelt_b8(vl, n);
  svuint8_t x = svld1(p, s), y = svld1_vnum(q, s, 1);
  svst1(p, d, x);
  svst1_vnum(q, d, 1, y);
#pragma clang loop unroll(disable)
  for (n -= 2 * vl; n > 0; n -= vl) { /* only with vectors of 16 bytes */
    s += vl;
    d += vl;
    p = svwhilelt_b8(0L, n);
    svst1_vnum(p, d, 1, svld1_vnum(p, s, 1));
  }
}

/* value[k] = first prefix[k] bytes of value[k-1] + the next suffix[k] bytes of
 * src. The first two vectors of the previous value stay in v0 and v1, so a short
 * prefix is never reloaded from two overlapping stores. The suffix is loaded at
 * src - prefix under a predicate that leaves out the prefix bytes, which puts
 * it in place without a shift and without touching memory before src. v1 is
 * stale after a value of up to one vector, but then the next prefix is as short. */
long decode_sve(uint8_t *dst, long nd, const uint8_t *src, long ns, const uint32_t *prefix, long np,
                const uint32_t *suffix, long n) {
  uint8_t *d = dst;
  svuint8_t v0 = svundef_u8(), v1 = svundef_u8(); /* the first prefix is 0 */
  long prev = 0; /* length of the previous value */
  const long vl = svcntb();
  for (long k = 0; k < n; k++) {
    long p = prefix[k], s = suffix[k], len = p + s;
    const uint8_t *in = (const uint8_t *)((uintptr_t)src - p), *old = d - prev;
    svbool_t pp = svwhilelt_b8(0L, p), pv = svwhilelt_b8(0L, len);
    v0 = svsel(pp, v0, svld1(svbic_z(pv, pv, pp), in));
    svst1(pv, d, v0);
    if (len > vl) {
      pp = svwhilelt_b8(vl, p);
      pv = svwhilelt_b8(vl, len);
      v1 = svsel(pp, v1, svld1_vnum(svbic_z(pv, pv, pp), in, 1));
      svst1_vnum(pv, d, 1, v1);
      if (__builtin_expect(len > 2 * vl, 0)) {
        long c = p > 2 * vl ? p : 2 * vl; /* prefix bytes are complete up to here */
        if (p > 2 * vl) copy(d + 2 * vl, old + 2 * vl, p - 2 * vl);
        if (len > c) copy(d + c, in + c, len - c);
      }
    }
    d += len;
    src += s;
    prev = len;
  }
  return d - dst;
}
