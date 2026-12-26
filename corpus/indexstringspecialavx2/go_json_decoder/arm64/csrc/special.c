#include <arm_sve.h>
#include <stdint.h>

typedef struct {
  long index;
  uint64_t high;
} result;

/* Finds the first quote, backslash or control character. x ^ 2 maps the quote
 * to 0x20, the space to 0x22 and the control characters to themselves, so
 * x ^ 2 <= 0x20 finds two of the three classes. Each comparison is governed by
 * the result of an earlier one: a lane stays set while no byte is special.
 *
 * Most strings end in the first vector. After it, a loop skips blocks of four
 * vectors, and the block with the hit or the end is resolved without branches:
 * the lanes before the first hit are found with brkb and carried through the
 * four vectors with brkpb. */
#define PLAIN(g, x) svcmpne(svcmpgt(g, sveor_x(all, x, two), 0x20), x, 0x5c)

result index_special(const uint8_t *p, long n) {
  svbool_t all = svptrue_b8();
  svuint8_t two = svdup_u8(2);
  __asm__("" : "+w"(two)); /* keeps the constant in a register */
  const uint8_t *start = p;
  long vl = svcntb();
  svbool_t t = svwhilelt_b8(0L, n);
  svuint8_t a = svld1(t, p), acc = a;
  t = svnot_z(all, PLAIN(t, a));
  if (svptest_any(all, t)) {
    t = svbrkb_z(all, t);
    return (result){svcntp_b8(all, t), svptest_any(all, svcmpgt(t, a, 0x7f))};
  }
  p += vl;
  n -= vl;
  for (; n >= 4 * vl; n -= 4 * vl, p += 4 * vl) {
    svuint8_t b, c, d;
    a = svld1_vnum(all, p, 0), b = svld1_vnum(all, p, 1);
    c = svld1_vnum(all, p, 2), d = svld1_vnum(all, p, 3);
    svbool_t x = PLAIN(all, a), y = PLAIN(all, b);
    x = PLAIN(x, c);
    y = PLAIN(y, d);
    if (svptest_any(all, svnand_z(all, x, y))) break;
    acc = svorr_x(all, acc, svorr_x(all, svorr_x(all, a, b), svorr_x(all, c, d)));
  }
  const uint8_t *q = p;
#define STEP(k, BREAK) \
  t = svwhilelt_b8(k * vl, n); \
  a = svld1_vnum(t, p, k); \
  t = svnot_z(all, PLAIN(t, a)); \
  g = BREAK; \
  acc = svorr_m(g, acc, a); \
  q += svcntp_b8(all, g);
  svbool_t g;
  STEP(0L, svbrkb_z(all, t))
  STEP(1, svbrkpb_z(all, g, t))
  STEP(2, svbrkpb_z(all, g, t))
  STEP(3, svbrkpb_z(all, g, t))
  return (result){q - start, svptest_any(all, svcmpgt(all, acc, 0x7f))};
}
