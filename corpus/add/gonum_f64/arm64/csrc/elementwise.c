/* Elementwise add, sub and mul of float slices.
 * W is the element width in bits, OP is add, sub or mul.
 * NEON runs whole blocks of 8 vectors and at most one of 4, SVE predicates finish
 * the rest. */
#include <arm_neon.h>
#include <arm_sve.h>

#define CAT_(a, b) a##b
#define CAT(a, b) CAT_(a, b)

#if W == 32
typedef float T;
typedef float32x4_t V;
typedef svfloat32_t S;
#define LOAD vld1q_f32
#define STORE vst1q_f32
#define DUP vdupq_n_f32
#define SDUP svdup_f32
#define VOP(a, b) CAT(CAT(v, OP), q_f32)(a, b)
#define WHILE svwhilelt_b32
#define ALL svptrue_b32()
#define CNT svcntw()
#else
typedef double T;
typedef float64x2_t V;
typedef svfloat64_t S;
#define LOAD vld1q_f64
#define STORE vst1q_f64
#define DUP vdupq_n_f64
#define SDUP svdup_f64
#define VOP(a, b) CAT(CAT(v, OP), q_f64)(a, b)
#define WHILE svwhilelt_b64
#define ALL svptrue_b64()
#define CNT svcntd()
#endif
#define SOP(a, b) CAT(CAT(sv, OP), _x)(ALL, a, b)
#define PER ((long)(sizeof(V) / sizeof(T)))
#define INLINE static inline __attribute__((always_inline))

/* Four vectors at offset o: all loads before the first store. The scheduler of clang is
 * switched off for this file, it makes the loop 3% slower. */
#define HALF(o)                                                                        \
  {                                                                                    \
    V r0 = LOAD(a + o), r1 = LOAD(a + o + PER);                                        \
    V s0 = LOAD(b + o), s1 = LOAD(b + o + PER);                                        \
    V r2 = LOAD(a + o + 2 * PER), r3 = LOAD(a + o + 3 * PER);                          \
    V s2 = LOAD(b + o + 2 * PER), s3 = LOAD(b + o + 3 * PER);                          \
    r0 = VOP(r0, s0), r1 = VOP(r1, s1), r2 = VOP(r2, s2), r3 = VOP(r3, s3);            \
    STORE(d + o, r0);                                                                  \
    STORE(d + o + PER, r1);                                                            \
    STORE(d + o + 2 * PER, r2);                                                        \
    STORE(d + o + 3 * PER, r3);                                                        \
  }
/* one block of N vectors. An output that starts 4 vectors or more behind an input gets
 * the result of the plain loop, as on amd64. */
#define SLICES(N)                                                                      \
  {                                                                                    \
    HALF(0)                                                                            \
    if (N == 8) HALF(4 * PER)                                                          \
    n -= N * PER, a += N * PER, b += N * PER, d += N * PER;                            \
  }
#define CONSTANT(N)                                                                    \
  {                                                                                    \
    V r[N];                                                                            \
    _Pragma("unroll") for (int j = 0; j < N; j++) r[j] = VOP(LOAD(a + j * PER), k);    \
    _Pragma("unroll") for (int j = 0; j < N; j++) STORE(d + j * PER, r[j]);            \
    n -= N * PER, a += N * PER, d += N * PER;                                          \
  }

INLINE void slices(const T *a, const T *b, T *d, long n) {
  while (n >= 8 * PER) SLICES(8)
  if (n >= 4 * PER) SLICES(4)
  long i = 0;
  svbool_t p = WHILE(i, n);
  while (svptest_first(ALL, p)) {
    svst1(p, d + i, SOP(svld1(p, a + i), svld1(p, b + i)));
    i += CNT;
    p = WHILE(i, n);
  }
}

INLINE void constant(T c, const T *a, T *d, long n) {
  V k = DUP(c);
  S z = SDUP(c);
  while (n >= 8 * PER) CONSTANT(8)
  if (n >= 4 * PER) CONSTANT(4)
  long i = 0;
  svbool_t p = WHILE(i, n);
  while (svptest_first(ALL, p)) {
    svst1(p, d + i, SOP(svld1(p, a + i), z));
    i += CNT;
    p = WHILE(i, n);
  }
}

/* y = x1 OP x2; the length is that of x1 */
void op_slices(const T *x1, long n, const T *x2, long n2, T *y, long ny) { slices(x1, x2, y, n); }

/* dst = dst OP s for the shorter length */
void op_inplace(T *dst, long nd, const T *s, long ns) { slices(dst, s, dst, nd < ns ? nd : ns); }

/* y = x OP c */
void op_const(T c, const T *x, long n, T *y, long ny) { constant(c, x, y, n); }

/* x = x OP c */
void op_const_inplace(T c, T *x, long n) { constant(c, x, x, n); }
