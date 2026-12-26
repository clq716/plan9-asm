// Origin: the polynomial from nlpodyssey/spago, mat/internal/matfuncs/log_amd64.s (BSD-2-Clause).

/* y[i] = log(x[i]) for eight floats, the Cephes polynomial of the amd64 original.
   Every product and sum is rounded on its own (build with -ffp-contract=off), so
   the results are the same bits. */
#include <arm_neon.h>

#define Q(x) {x, x, x, x}
static const float K[][4] = {
    {0x1.204376p-4f /* c0 */, -0x1.bd0106p-13f, 0x1.63p-1f /* ln 2 in two parts */, 0.5f},
    Q(0x1p-126f), /* the smallest normal number */
    Q(0x1.6a09e6p-1f), /* sqrt(1/2) */
    Q(-0x1.d7a37p-4f), /* c1.. */
    Q(0x1.de4a34p-4f),
    Q(-0x1.fcba9ep-4f),
    Q(0x1.23d37ep-3f),
    Q(-0x1.555cap-3f),
    Q(0x1.999d58p-3f),
    Q(-0x1.fffff8p-3f),
    Q(0x1.555554p-2f),
};

void log8(const float *x, long nx, float *y, long ny) {
  const float(*t)[4] = K;
  __asm__("" : "+r"(t)); /* load the constants, clang would build each from two MOVs and a DUP */
  float32x4_t k = vld1q_f32(t[0]), tiny = vld1q_f32(t[1]), r = vld1q_f32(t[2]), c1 = vld1q_f32(t[3]),
              c2 = vld1q_f32(t[4]), c3 = vld1q_f32(t[5]), c4 = vld1q_f32(t[6]), c5 = vld1q_f32(t[7]),
              c6 = vld1q_f32(t[8]), c7 = vld1q_f32(t[9]), c8 = vld1q_f32(t[10]);
  float32x4_t one = vdupq_n_f32(1);
  int32x4_t root = vreinterpretq_s32_f32(r), frac = vdupq_n_s32(0x7fffff);
  float32x4_t a = vld1q_f32(x), b = vld1q_f32(x + 4);
#define BOTH(S) S(a) S(b)
/* Like MAXPS, a NaN becomes the smallest normal number. Then x = v * 2^i with v in
   [sqrt(1/2), sqrt(2)): counting the bits from sqrt(1/2) makes the exponent field
   change there. v-1 is exact, as in the original. */
#define SPLIT(v)                                                                              \
  uint32x4_t neg##v = vclezq_f32(v);                                                          \
  int32x4_t u##v = vreinterpretq_s32_f32(vbslq_f32(vcgtq_f32(v, tiny), v, tiny));             \
  u##v = vsubq_s32(u##v, root);                                                               \
  float32x4_t e##v = vcvtq_f32_s32(vshrq_n_s32(u##v, 23));                                    \
  v = vsubq_f32(vreinterpretq_f32_s32(vaddq_s32(vandq_s32(u##v, frac), root)), one);
#define POLY(v)                                               \
  float32x4_t p##v = vaddq_f32(vmulq_laneq_f32(v, k, 0), c1); \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c2);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c3);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c4);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c5);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c6);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c7);                   \
  p##v = vaddq_f32(vmulq_f32(p##v, v), c8);
#define SUM(v)                                                 \
  float32x4_t z##v = vmulq_f32(v, v);                          \
  p##v = vmulq_f32(vmulq_f32(p##v, v), z##v);                  \
  p##v = vaddq_f32(p##v, vmulq_laneq_f32(e##v, k, 1));         \
  p##v = vsubq_f32(p##v, vmulq_laneq_f32(z##v, k, 3));         \
  v = vaddq_f32(vaddq_f32(v, p##v), vmulq_laneq_f32(e##v, k, 2)); \
  v = vreinterpretq_f32_u32(vorrq_u32(vreinterpretq_u32_f32(v), neg##v));
  BOTH(SPLIT) BOTH(POLY) BOTH(SUM)
  vst1q_f32(y, a);
  vst1q_f32(y + 4, b);
}
