// Origin: the polynomial from nlpodyssey/spago, mat/internal/matfuncs/exp_amd64.s (BSD-2-Clause).

/* y[i] = exp(x[i]) for eight floats, the Cephes polynomial of the amd64 original.
   Every product and sum is rounded on its own (build with -ffp-contract=off), so
   the results are the same bits. */
#include <arm_neon.h>

#define Q(x) {x, x, x, x}
static const float K[][4] = {
    {0x1.715476p0f /* log2 e */, -0x1.63p-1f, 0x1.bd0106p-13f /* -ln 2 in two parts */, 0x1.a0d2cep-13f /* c0 */},
    Q(0x1.61814ap6f),  /* 88.376: exp is just below the largest float */
    Q(-0x1.61814ap6f),
    Q(0.5f),
    Q(0x1.6e879cp-10f), /* c1.. */
    Q(0x1.11121p-7f),
    Q(0x1.555382p-5f),
    Q(0x1.555554p-3f),
    Q(1.0f),
};

void exp8(const float *x, long nx, float *y, long ny) {
  const float(*t)[4] = K;
  __asm__("" : "+r"(t)); /* load the constants, clang would build each from two MOVs and a DUP */
  float32x4_t k = vld1q_f32(t[0]), hi = vld1q_f32(t[1]), lo = vld1q_f32(t[2]), half = vld1q_f32(t[3]),
              c1 = vld1q_f32(t[4]), c2 = vld1q_f32(t[5]), c3 = vld1q_f32(t[6]), c4 = vld1q_f32(t[7]),
              one = vld1q_f32(t[8]);
  float32x4_t a = vld1q_f32(x), b = vld1q_f32(x + 4);
#define BOTH(S) S(a) S(b)
/* MINPS turns a NaN, also a signalling one, into the upper limit; FMINNM would not */
#define CLAMP(v) v = vbslq_f32(vcltq_f32(v, hi), vmaxq_f32(v, lo), hi);
#define SPLIT(v)                                                \
  float32x4_t n##v = vaddq_f32(vmulq_laneq_f32(v, k, 0), half); \
  int32x4_t e##v = vcvtmq_s32_f32(n##v);                        \
  n##v = vrndmq_f32(n##v);                                      \
  v = vaddq_f32(v, vmulq_laneq_f32(n##v, k, 1));                \
  v = vaddq_f32(v, vmulq_laneq_f32(n##v, k, 2));
#define POLY(v)                                                  \
  float32x4_t p##v = vaddq_f32(vmulq_laneq_f32(v, k, 3), c1);    \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c2);                      \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c3);                      \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c4);                      \
  p##v = vaddq_f32(vmulq_f32(p##v, v), half);                    \
  p##v = vmulq_f32(p##v, vmulq_f32(v, v));                       \
  v = vaddq_f32(vaddq_f32(v, p##v), one);
/* the factor 2^n is made from the exponent bits, 0 for n = -127 */
#define SCALE(v) v = vmulq_f32(v, vreinterpretq_f32_s32(vaddq_s32(vshlq_n_s32(e##v, 23), vreinterpretq_s32_f32(one))));
  BOTH(CLAMP) BOTH(SPLIT) BOTH(POLY) BOTH(SCALE)
  vst1q_f32(y, a);
  vst1q_f32(y + 4, b);
}
