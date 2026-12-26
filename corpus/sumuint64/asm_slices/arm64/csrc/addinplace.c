#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* x[i] += y[i] with wrap-around for i < min(nx, ny). W is the element width in
 * bits (cflags -DW=8, 16, 32 or 64). NEON runs blocks of 8 vectors and at most
 * one of 4, SVE predicates finish the rest. All loads of a block come before its
 * first store, so x and y may be the same slice. */
#define CAT_(a, b, c) a##b##c
#define CAT(a, b, c) CAT_(a, b, c)
typedef CAT(uint, W, _t) T;
#define LOAD CAT(vld1q_u, W, )
#define STORE CAT(vst1q_u, W, )
#define ADD CAT(vaddq_u, W, )
#define WHILE CAT(svwhilelt_b, W, _s64)
#define ALL CAT(svptrue_b, W, )()
#define PER (128 / W)
#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                  \
  {                                                                               \
    V r[N];                                                                       \
    UNROLL for (int j = 0; j < N; j++)                                            \
      r[j] = ADD(LOAD(x + j * PER), LOAD(y + j * PER));                           \
    UNROLL for (int j = 0; j < N; j++) STORE(x + j * PER, r[j]);                  \
    n -= N * PER, x += N * PER, y += N * PER;                                     \
  }
#if W == 8
typedef uint8x16_t V;
#elif W == 16
typedef uint16x8_t V;
#elif W == 32
typedef uint32x4_t V;
#else
typedef uint64x2_t V;
#endif

void add_inplace(T *x, long nx, const T *y, long ny) {
  long n = nx < ny ? nx : ny;
  while (n >= 8 * PER) BLOCK(8)
  if (n >= 4 * PER) BLOCK(4)
  long i = 0;
  svbool_t p = WHILE(i, n);
  while (svptest_first(ALL, p)) {
    svst1(p, x + i, svadd_x(p, svld1(p, x + i), svld1(p, y + i)));
    i += svcntb() / sizeof(T);
    p = WHILE(i, n);
  }
}
