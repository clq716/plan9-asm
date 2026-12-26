#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

/* UTF-8 validation with the three table lookups of "Validating UTF-8 In Less
 * Than One Instruction Per Byte" (Keiser, Lemire, 2020). Each bit is a kind of
 * error of two bytes in a row; the three nibbles agree on it only if the pair
 * has this error. */
#define SHORT 1       /* a leading byte without its continuation */
#define LONG 2        /* a continuation byte after ASCII */
#define OVER3 4       /* e0 80-9f */
#define LARGE 8       /* f4 90-bf, f5-ff 90-bf */
#define SURR 16       /* ed a0-bf */
#define OVER2 32      /* c0-c1 */
#define OVER4 64      /* f0 80-8f, f5-ff 80-8f */
#define CONTS 128     /* two continuation bytes, correct for bytes 3 and 4 */
#define CARRY (SHORT | LONG | CONTS)
#define L2 (CARRY | LARGE | OVER4)
#define C2 (LONG | OVER2 | CONTS)
static const uint8_t tables[64] = {
    /* high nibble of the first byte */
    LONG, LONG, LONG, LONG, LONG, LONG, LONG, LONG, CONTS, CONTS, CONTS, CONTS,
    SHORT | OVER2, SHORT, SHORT | OVER3 | SURR, SHORT | LARGE | OVER4,
    /* low nibble of the first byte */
    CARRY | OVER3 | OVER2 | OVER4, CARRY | OVER2, CARRY, CARRY, CARRY | LARGE,
    L2, L2, L2, L2, L2, L2, L2, L2, L2 | SURR, L2, L2,
    /* high nibble of the second byte */
    SHORT, SHORT, SHORT, SHORT, SHORT, SHORT, SHORT, SHORT, C2 | OVER3 | OVER4,
    C2 | OVER3 | LARGE, C2 | SURR | LARGE, C2 | SURR | LARGE, SHORT, SHORT, SHORT, SHORT,
    /* the largest last bytes of a vector that leave no character open */
    255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 0xef, 0xdf, 0xbf};

typedef struct {
  uint8x16_t t1, t2, t3, k15, k60, k70, k80;
} consts;

/* the errors of the pairs that end in v; p is the vector before v */
static inline uint8x16_t errors(uint8x16_t p, uint8x16_t v, const consts *c) {
  uint8x16_t p1 = vextq_u8(p, v, 15), p2 = vextq_u8(p, v, 14), p3 = vextq_u8(p, v, 13);
  uint8x16_t e = vandq_u8(vandq_u8(vqtbl1q_u8(c->t1, vshrq_n_u8(p1, 4)), vqtbl1q_u8(c->t2, vandq_u8(p1, c->k15))),
                          vqtbl1q_u8(c->t3, vshrq_n_u8(v, 4)));
  /* bytes 3 and 4 must be continuation bytes: the top bit is set from e0 and f0 */
  uint8x16_t must = vorrq_u8(vqsubq_u8(p2, c->k60), vqsubq_u8(p3, c->k70));
  return veorq_u8(e, vandq_u8(must, c->k80));
}

uint8_t validate(const uint8_t *s, long n) {
#define V(k) vld1q_u8(s + 16 * (k))
  /* skip ASCII at the beginning */
  for (; n >= 128; n -= 128, s += 128) {
    uint8x16_t a = vorrq_u8(V(0), V(1)), b = vorrq_u8(V(2), V(3));
    uint8x16_t c = vorrq_u8(V(4), V(5)), d = vorrq_u8(V(6), V(7));
    if (vmaxvq_u8(vorrq_u8(vorrq_u8(a, b), vorrq_u8(c, d))) > 0x7f) break;
  }
  svbool_t all = svptrue_b8();
  if (n < 128) {
    svbool_t g = svwhilelt_b8(0L, n);
    if (!svptest_first(all, g)) return 3;
    svuint8_t acc = svdup_u8(0);
    long i = 0;
    do {
      acc = svorr_x(all, acc, svld1(g, s + i));
      i += svcntb();
      g = svwhilelt_b8(i, n);
    } while (svptest_first(all, g));
    if (!svptest_any(all, svcmpgt(all, acc, 0x7f))) return 3;
  }
  /* there is a byte of 0x80 or more */
  const uint8_t *t = tables;
  __asm__("" : "+r"(t));
  consts c = {vld1q_u8(t), vld1q_u8(t + 16), vld1q_u8(t + 32), vdupq_n_u8(15), vdupq_n_u8(0x60), vdupq_n_u8(0x70), vdupq_n_u8(0x80)};
  uint8x16_t open = vld1q_u8(t + 48);
  uint8x16_t err = vdupq_n_u8(0), prev = err;
  for (; n >= 64; n -= 64, s += 64) {
    uint8x16_t v0 = V(0), v1 = V(1), v2 = V(2), v3 = V(3);
    uint8x16_t o = vorrq_u8(vorrq_u8(v0, v1), vorrq_u8(v2, v3));
    if (vmaxvq_u8(o) <= 0x7f) {
      err = vorrq_u8(err, vqsubq_u8(prev, open));
    } else {
      uint8x16_t e0 = errors(prev, v0, &c), e1 = errors(v0, v1, &c);
      uint8x16_t e2 = errors(v1, v2, &c), e3 = errors(v2, v3, &c);
      err = vorrq_u8(err, vorrq_u8(vorrq_u8(e0, e1), vorrq_u8(e2, e3)));
    }
    prev = v3;
  }
#pragma clang loop unroll(disable)
  for (; n > 0; n -= 16, s += 16) {
    /* zeros after the end; they are ASCII and show an open character */
    uint8x16_t v = svget_neonq(svld1(svwhilelt_b8(0L, n), s));
    err = vorrq_u8(err, errors(prev, v, &c));
    prev = v;
  }
  err = vorrq_u8(err, vqsubq_u8(prev, open));
  return vmaxvq_u8(err) == 0;
}
