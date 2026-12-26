/* Minimum and maximum of a slice in one pass, two zeros for an empty one. The
   macros give the element type T, its intrinsic suffix E (f64, s32, ...), its
   width BITS and for floats NM=nm (the instructions that treat -0 < +0). */
#include <arm_neon.h>
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>

#define CAT_(a, b) a##b
#define CAT(a, b) CAT_(a, b)
#ifndef NM
#define NM
#endif
#define MIN CAT(min, NM)
#define MAX CAT(max, NM)
#define ACROSS(op, x) CAT(CAT(sv, op), v)(all, x)

typedef struct { T min, max; } pair;

pair bounds(const T *a, long n) {
  if (n <= 0) return (pair){0, 0};
  const svbool_t all = CAT(svptrue_b, BITS)();
  __auto_type lo = CAT(svdup_n_, E)(a[0]);
  __auto_type hi = lo;
  const long w = svcntb() / sizeof(T);
#ifdef USE_NEON
  /* NEON sustains more loads plus operations per cycle than SVE on the
     Kunpeng 920B. */
#define VOP(op, x, y) CAT(CAT(CAT(v, op), q_), E)(x, y)
#define L (128 / BITS)
#define WIDE(m) svdupq_lane(CAT(svset_neonq_, E)(CAT(svundef_, E)(), m), 0)
  if (n >= 8 * L) {
    __auto_type m0 = CAT(vld1q_dup_, E)(a);
    __auto_type m1 = m0, m2 = m0, m3 = m0, m4 = m0, m5 = m0, m6 = m0, m7 = m0;
    __auto_type M0 = m0, M1 = m0, M2 = m0, M3 = m0, M4 = m0, M5 = m0, M6 = m0, M7 = m0;
    do {
#define S(k) { __auto_type x = CAT(vld1q_, E)(a + k * L); m##k = VOP(MIN, m##k, x); M##k = VOP(MAX, M##k, x); }
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
      a += 8 * L;
      n -= 8 * L;
    } while (n >= 8 * L);
#define TREE(op, m) VOP(op, VOP(op, VOP(op, m##0, m##1), VOP(op, m##2, m##3)), VOP(op, VOP(op, m##4, m##5), VOP(op, m##6, m##7)))
    lo = WIDE(TREE(MIN, m));
    hi = WIDE(TREE(MAX, M));
    if (n == 0) goto done;
  }
#else
  /* NEON has no 64-bit integer min and max. */
#define J(op, x, y) CAT(CAT(sv, op), _x)(all, x, y)
  if (n >= 4 * w) {
    __auto_type m1 = lo, m2 = lo, m3 = lo;
    __auto_type M1 = lo, M2 = lo, M3 = lo;
    do {
#define S(m, M, k) { __auto_type x = svld1_vnum(all, a, k); m = J(MIN, m, x); M = J(MAX, M, x); }
      S(lo, hi, 0) S(m1, M1, 1) S(m2, M2, 2) S(m3, M3, 3)
      a += 4 * w;
      n -= 4 * w;
    } while (n >= 4 * w);
    lo = J(MIN, J(MIN, lo, m1), J(MIN, m2, m3));
    hi = J(MAX, J(MAX, hi, M1), J(MAX, M2, M3));
    if (n == 0) goto done;
  }
#endif
  {
    long i = 0;
    svbool_t p = CAT(svwhilelt_b, BITS)(i, n);
    do {
      __auto_type x = svld1(p, a + i);
      lo = CAT(CAT(sv, MIN), _m)(p, lo, x);
      hi = CAT(CAT(sv, MAX), _m)(p, hi, x);
      i += w;
      p = CAT(svwhilelt_b, BITS)(i, n);
    } while (svptest_first(all, p));
  }
done:
  return (pair){ACROSS(MIN, lo), ACROSS(MAX, hi)};
}
