/* Elementwise division of float slices, W is the element width in bits.
 * NEON only: the 256-bit SVE divide of this CPU needs as long as two 128-bit
 * divides or longer, and a scalar or short divide finishes a tail sooner. */
#include <arm_neon.h>

#if W == 32
typedef float T;
typedef float32x4_t V;
#define LOAD vld1q_f32
#define STORE vst1q_f32
#define DIV vdivq_f32
#else
typedef double T;
typedef float64x2_t V;
#define LOAD vld1q_f64
#define STORE vst1q_f64
#define DIV vdivq_f64
#endif
#define PER ((long)(sizeof(V) / sizeof(T)))

/* one block of N vectors: all loads before the first store */
#define BLOCK(N)                                                                       \
  {                                                                                    \
    V r[N];                                                                            \
    _Pragma("unroll") for (int j = 0; j < N; j++)                                      \
      r[j] = DIV(LOAD(a + j * PER), LOAD(b + j * PER));                                \
    _Pragma("unroll") for (int j = 0; j < N; j++) STORE(d + j * PER, r[j]);            \
    a += N * PER, b += N * PER, d += N * PER;                                          \
  }

/* 8 vectors in two halves, which costs nothing. An output that starts 4 vectors or
 * more behind an input gets the result of the plain loop, as on amd64. */
#define HALVES                                                                         \
  _Pragma("unroll") for (int h = 0; h < 8; h += 4) {                                   \
    V r[4];                                                                            \
    _Pragma("unroll") for (int j = 0; j < 4; j++)                                      \
      r[j] = DIV(LOAD(a + (h + j) * PER), LOAD(b + (h + j) * PER));                    \
    _Pragma("unroll") for (int j = 0; j < 4; j++) STORE(d + (h + j) * PER, r[j]);      \
  }                                                                                    \
  a += 8 * PER, b += 8 * PER, d += 8 * PER;

static inline __attribute__((always_inline)) void slices(const T *a, const T *b, T *d, long n) {
  for (; n >= 8 * PER; n -= 8 * PER) { HALVES }
  if (n & 4 * PER) BLOCK(4)
  if (n & 2 * PER) BLOCK(2)
  if (n & PER) BLOCK(1)
#if W == 32
  if (n & 2) {
    vst1_f32(d, vdiv_f32(vld1_f32(a), vld1_f32(b)));
    a += 2, b += 2, d += 2;
  }
#endif
  if (n & 1) *d = *a / *b;
}

/* y = x1 / x2; the length is that of x1 */
void op_slices(const T *x1, long n, const T *x2, long n2, T *y, long ny) { slices(x1, x2, y, n); }

/* dst = dst / s for the shorter length */
void op_inplace(T *dst, long nd, const T *s, long ns) { slices(dst, s, dst, nd < ns ? nd : ns); }

/* dst = x / y for the shortest length */
void op_to(T *dst, long nd, const T *x, long nx, const T *y, long ny) {
  long n = nd < nx ? nd : nx;
  slices(x, y, dst, n < ny ? n : ny);
}
