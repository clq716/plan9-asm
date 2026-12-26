/* Largest or smallest element of a slice, 0 for an empty one. The macros give
   OP (max, min), the element type T, its intrinsic suffix E (f32, s64, ...) and
   its width BITS. For floats a NaN wins and -0 < +0, like Go's max and min. */
#include <arm_neon.h>
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>

#define CAT_(a, b) a##b
#define CAT(a, b) CAT_(a, b)
#define WHILELT CAT(svwhilelt_b, BITS)
#define ACROSS(x) CAT(CAT(sv, OP), v)(all, x)

T reduce(const T *a, long n) {
  if (n <= 0) return 0;
  svbool_t all = svptrue_b8();
  __auto_type r = CAT(svdup_n_, E)(a[0]);
  const long w = svcntb() / sizeof(T);
  long i = 0;
#ifdef USE_NEON
  /* Measured on the Kunpeng 920B: the same speed as SVE up to about 1000 elements
     and up to 20% faster beyond that. */
#define VOP CAT(CAT(CAT(v, OP), q_), E)
#define L (128 / BITS)
  if (n >= 8 * L) {
    __auto_type m0 = CAT(vld1q_dup_, E)(a);
    __auto_type m1 = m0, m2 = m0, m3 = m0, m4 = m0, m5 = m0, m6 = m0, m7 = m0;
    do {
#define S(k) m##k = VOP(m##k, CAT(vld1q_, E)(a + i + k * L));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
      i += 8 * L;
    } while (i + 8 * L <= n);
    m0 = VOP(VOP(VOP(m0, m1), VOP(m2, m3)), VOP(VOP(m4, m5), VOP(m6, m7)));
    r = svdupq_lane(CAT(svset_neonq_, E)(CAT(svundef_, E)(), m0), 0);
    if (i >= n) return ACROSS(r);
  }
#else
  /* NEON has no 64-bit integer max and min. */
#define J CAT(CAT(sv, OP), _x)
  if (n >= 4 * w) {
    __auto_type m1 = r, m2 = r, m3 = r;
    do {
#define S(m, k) m = J(all, m, svld1_vnum(all, a + i, k));
      S(r, 0) S(m1, 1) S(m2, 2) S(m3, 3)
      i += 4 * w;
    } while (i + 4 * w <= n);
    r = J(all, J(all, r, m1), J(all, m2, m3));
    if (i >= n) return ACROSS(r);
  }
#endif
  do {
    svbool_t p = WHILELT(i, n);
    r = CAT(CAT(sv, OP), _m)(p, r, svld1(p, a + i));
    i += w;
  } while (i < n);
  return ACROSS(r);
}
