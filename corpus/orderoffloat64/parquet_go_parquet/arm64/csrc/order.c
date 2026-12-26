/* Is a slice ascending (1), descending (-1) or neither (0)? The macros give the
   element type T and its width BITS; FLOAT selects the comparisons that treat a
   NaN like UCOMISS + JBE / JAE on amd64. */
#include <arm_sve.h>
#include <stdint.h>

#define CAT_(a, b) a##b
#define CAT(a, b) CAT_(a, b)
#define W (256 / BITS) /* elements per vector in the unrolled loop */
#if BITS == 32
#define CNT w
#else
#define CNT d
#endif

/* Whether all pairs a[i-1], a[i] with 0 <= i < n are in order; n > 0. */
static inline __attribute__((always_inline)) _Bool sorted(const T *a, long n, int down) {
  long w = CAT(svcnt, CNT)();
  __asm__("" : "+r"(w)); /* keeps the test for 256-bit vectors in one place */
  svbool_t all = CAT(svptrue_b, BITS)(), t = CAT(svwhilelt_b, BITS)(0L, n);
/* the pairs of t in the wrong order; an unordered pair fits only "ascending" */
#ifdef FLOAT
#define BAD(q, x) (down ? svnot_z(t, svcmpge(t, q, x)) : svcmpgt(t, q, x))
#else
#define BAD(q, x) (down ? svcmplt(t, q, x) : svcmpgt(t, q, x))
#endif
  /* Unsorted data mostly ends here. */
  if (svptest_any(all, BAD(svld1(t, a - 1), svld1(t, a)))) return 0;
  a += w;
  n -= w;
  if (w == W && n >= 5 * W) {
    /* Unaligned loads are slow when they cross a cache line: go back to an
       aligned address and build the preceding elements with EXT. */
    long back = (uintptr_t)a % 32 / sizeof(T);
    a -= back;
    n += back;
    __auto_type p = svld1(all, a - w); /* only its last element matters */
    do {
/* q = the predecessors of x */
#define NEXT(k, x, q) \
  __auto_type x = svld1_vnum(all, a, k); \
  __auto_type q = svext(p, x, W - 1); \
  p = x;
/* Each comparison is governed by the result of an earlier one: a lane stays set
   while all its pairs are in order. That saves the ORs. */
#define G(g, k) ({ NEXT(k, x, q) down ? svcmpge(g, q, x) : svcmple(g, q, x); })
      svbool_t v = G(all, 0), y = G(all, 1);
      v = G(v, 2);
      y = G(y, 3);
      if (svptest_any(all, svnand_z(all, v, y))) {
#ifdef FLOAT
        /* It may be a NaN, which fits "ascending": the exact loop goes on. */
        if (!down) break;
#endif
        return 0;
      }
      __asm__ volatile(""); /* keeps the branch, clang prefers a slow CSEL */
      a += 4 * W;
      n -= 4 * W;
    } while (n >= 4 * W);
  }
  long i = 0;
  t = CAT(svwhilelt_b, BITS)(i, n);
  while (svptest_first(all, t)) {
    if (svptest_any(all, BAD(svld1(t, a - 1), svld1(t, a)))) return 0;
    a += w;
    i += w;
    t = CAT(svwhilelt_b, BITS)(i, n);
  }
  return 1;
}

long order(const T *a, long n) {
  if (--n <= 0) return 0;
  a++;
  if (sorted(a, n, 0)) return 1;
  return -(long)sorted(a, n, 1);
}
