/* out[u] = sum of q[i]*kt[i*np+u] over i = 0 to 31, u < np, np a multiple of 16.
   Each column is summed in the order of i without fused operations, which gives
   the bits of the original. */
#include <arm_neon.h>

#define INLINE static inline __attribute__((always_inline))
#define ONCE _Pragma("clang loop unroll(disable)")

/* Adds the products of the given number of rows to N vectors of four columns. The sums
   start from zero for the first rows, otherwise from the values in out. */
INLINE void columns(const int N, const int rows, const int first, const float *q, const float *kt, long np, float *out) {
  float32x4_t s[8];
  for (int k = 0; k < N; k++) s[k] = first ? vdupq_n_f32(0) : vld1q_f32(out + 4 * k);
  ONCE for (int i = 0; i < rows; i += 4) {
    float32x4_t f = vld1q_f32(q + i);
#define ROW(l)                                                                                         \
  for (int k = 0; k < N; k++) s[k] = vaddq_f32(s[k], vmulq_laneq_f32(vld1q_f32(kt + 4 * k), f, l)); \
  kt += np;                                                                                            \
  __asm__("" : "+r"(kt));
    ROW(0) ROW(1) ROW(2) ROW(3)
  }
  for (int k = 0; k < N; k++) vst1q_f32(out + 4 * k, s[k]);
}

/* All columns, 32 at a time. */
INLINE void pass(const int rows, const int first, const float *q, const float *kt, long np, float *out) {
  ONCE for (long c = np >> 5; c; c--) {
    columns(8, rows, first, q, kt, np, out);
    kt += 32;
    out += 32;
  }
  if (np & 16) columns(4, rows, first, q, kt, np, out);
}

/* Long rows no longer stay in the L1 cache together, and rows of 4 KB compete for the same
   sets. Then four rows at a time are read from end to end, with the sums kept in out. */
void scores(const float *q, const float *kt, long np, float *out) {
  if (np < 1280 && np != 1024) {
    pass(32, 1, q, kt, np, out);
    return;
  }
  pass(4, 1, q, kt, np, out);
  ONCE for (int i = 4; i < 32; i += 4) {
    kt += 4 * np;
    pass(4, 0, q + i, kt, np, out);
  }
}
