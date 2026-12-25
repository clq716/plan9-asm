#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>

/* Sum of n integers modulo 2^BITS, BITS = 16 or 64. Eight 128-bit accumulators per
 * iteration, one optional block of four, then the rest under a predicate. */
#define CAT_(a, b, c) a##b##c
#define CAT(a, b, c) CAT_(a, b, c)
#if BITS == 64
typedef int64_t T;
typedef int64x2_t V;
#define WHILE svwhilelt_b64
#define CNT svcntd
#else
typedef int16_t T;
typedef int16x8_t V;
#define WHILE svwhilelt_b16
#define CNT svcnth
#endif
#define N(op) CAT(op, _s, BITS)
#define W ((long)(16 / sizeof(T)))

T sum(const T *x, long n) {
  V a0 = N(vdupq_n)(0);
  __asm__("" : "+w"(a0)); /* keeps clang from zeroing a0 twice */
  if (n >= 8 * W) {
    V a1 = N(vdupq_n)(0), a2 = a1, a3 = a1, a4 = a1, a5 = a1, a6 = a1, a7 = a1;
    do {
#define L(k) N(vld1q)(x + k * W)
#define S(k) a##k = N(vaddq)(a##k, L(k));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
      x += 8 * W;
      n -= 8 * W;
    } while (n >= 8 * W);
#define ADD4(a, b, c, d) N(vaddq)(N(vaddq)(a, b), N(vaddq)(c, d))
    a0 = N(vaddq)(ADD4(a0, a1, a2, a3), ADD4(a4, a5, a6, a7));
  }
  if (n >= 4 * W) {
    a0 = N(vaddq)(a0, ADD4(L(0), L(1), L(2), L(3)));
    x += 4 * W;
    n -= 4 * W;
  }
  /* the lanes above 128 bits are zero after any NEON instruction */
  CAT(svint, BITS, _t) s = N(svset_neonq)(N(svundef)(), a0);
  svbool_t all = CAT(svptrue_b, BITS, )(), p;
  long i = 0;
  p = WHILE(i, n);
  while (svptest_first(all, p)) {
    s = svadd_x(all, s, svld1(p, x + i));
    i += CNT();
    p = WHILE(i, n);
  }
  return (T)svaddv(all, s);
}
