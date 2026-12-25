/* Euclidean norm of n elements with a stride, see L2NormUnitary/csrc/norm.c:
   plain squares first, a second pass with scaling only if they overflowed or
   are tiny. Scalar sums were faster than pairs built with LD1 lane loads.
   Both passes use eight sums, so that the rounding errors of long inputs with
   equal elements stay small. */
static inline __attribute__((always_inline)) double squares(const double *q, unsigned long m, long inc, double k, _Bool scaled) {
  double s0 = 0;
#define S(i, j) { double v = q[j]; if (scaled) v *= k; s##i = __builtin_fma(v, v, s##i); }
  if (m >= 8) {
    double s1 = 0, s2 = 0, s3 = 0, s4 = 0, s5 = 0, s6 = 0, s7 = 0;
    long i2 = 2 * inc, i3 = 3 * inc, i4 = 4 * inc;
    __asm__("" : "+r"(i2), "+r"(i3), "+r"(i4)); /* no chain of eight additions */
    do {
      const double *y = q + i4;
      S(0, 0) S(1, inc) S(2, i2) S(3, i3)
      q = y;
      S(4, 0) S(5, inc) S(6, i2) S(7, i3)
      q += i4;
      m -= 8;
    } while (m >= 8);
    s0 = ((s0 + s1) + (s2 + s3)) + ((s4 + s5) + (s6 + s7));
  }
  if (m) {
#pragma clang loop unroll(disable) vectorize(disable)
    do {
      S(0, 0)
      q += inc;
    } while (--m);
  }
  return s0;
}

double norm(const double *x, long len, unsigned long n, long inc) {
  if (n == 0) return 0;
  double s = squares(x, n, inc, 0, 0);
  if (__builtin_expect(s >= 0x1p-900 && s <= 0x1.fffffffffffffp1023, 1)) return __builtin_sqrt(s);

  /* Too large, too small, zero, infinite or NaN. */
  double k = s < 0x1p-900 ? 0x1p600 : 0x1p-600;
  return __builtin_sqrt(squares(x, n, inc, k, 1)) / k;
}
