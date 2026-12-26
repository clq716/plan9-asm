/* out[j] = sum of a[i]*b[j*k+i], signed bytes, wrapping int32, k a multiple of 16.
   Build with -mllvm -enable-misched=0 -mllvm -enable-post-misched=0: "loads first,
   then the dot products", as written here, is 15% faster than clang's order. */
#include <arm_neon.h>
#include <stdint.h>

void dot4(const int8_t *a, const int8_t *b, long k, int32_t *out) {
  const int8_t *c = b + k, *d = c + k, *e = d + k;
  int32x4_t s0 = vdupq_n_s32(0), s1 = s0, t0 = s0, t1 = s0, u0 = s0, u1 = s0, v0 = s0, v1 = s0;
#define ROW(v, i) int8x16_t v##0 = vld1q_s8(v + (i)), v##1 = vld1q_s8(v + (i) + 16);
#define DOT(s, v) s##0 = vdotq_s32(s##0, a0, v##0), s##1 = vdotq_s32(s##1, a1, v##1);
#define PAIR(i)                                                                \
  {                                                                            \
    ROW(a, i) ROW(b, i) ROW(c, i) ROW(d, i) ROW(e, i)                          \
    DOT(s, b) DOT(t, c) DOT(u, d) DOT(v, e)                                    \
  }
#define NEXT(i) a += (i), b += (i), c += (i), d += (i), e += (i);
  for (; k >= 64; k -= 64) {
    /* the second half first: the pointer updates become part of its LDPs, and the
       empty asm keeps clang from addressing all rows with one index */
    PAIR(32) PAIR(0)
    NEXT(64)
    __asm__("" : "+r"(a), "+r"(b), "+r"(c), "+r"(d), "+r"(e));
  }
  if (k & 32) {
    PAIR(0)
    NEXT(32)
  }
  if (k & 16) {
    int8x16_t x = vld1q_s8(a);
    s0 = vdotq_s32(s0, x, vld1q_s8(b));
    t0 = vdotq_s32(t0, x, vld1q_s8(c));
    u0 = vdotq_s32(u0, x, vld1q_s8(d));
    v0 = vdotq_s32(v0, x, vld1q_s8(e));
  }
  s0 = vpaddq_s32(vaddq_s32(s0, s1), vaddq_s32(t0, t1));
  u0 = vpaddq_s32(vaddq_s32(u0, u1), vaddq_s32(v0, v1));
  vst1q_s32(out, vpaddq_s32(s0, u0));
}
