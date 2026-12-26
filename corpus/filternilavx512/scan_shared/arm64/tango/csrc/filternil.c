#include <arm_sve.h>
#include <stdint.h>

/* Moves the non-zero words of b[0:n] to the front, in order, and returns their
 * number. The stores are whole vectors; they stay behind the words that have
 * been loaded already, so nothing unread and nothing past n is overwritten. */
int32_t filter_nil(uint64_t *b, int32_t count) {
  uint64_t *s = b, *d = b;
  long n = count, w = svcntd();
  svbool_t t = svptrue_b64();
  for (; n >= 2 * w; n -= 2 * w, s += 2 * w) {
    svuint64_t x = svld1(t, s), y = svld1_vnum(t, s, 1);
    svbool_t p = svcmpne(t, x, 0), q = svcmpne(t, y, 0);
    uint64_t c = svcntp_b64(t, p), e = svcntp_b64(t, q);
    svst1(t, d, svcompact(p, x));
    svst1(t, d + c, svcompact(q, y));
    d += c + e;
  }
  long i = 0;
  svbool_t g = svwhilelt_b64(i, n);
  while (svptest_first(t, g)) {
    svuint64_t x = svld1(g, s + i);
    svbool_t p = svcmpne(g, x, 0);
    svst1(g, d, svcompact(p, x));
    d += svcntp_b64(t, p);
    i += w;
    g = svwhilelt_b64(i, n);
  }
  return d - b;
}
