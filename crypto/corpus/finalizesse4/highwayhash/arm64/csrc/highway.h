#include <arm_neon.h>
#include <stdint.h>

// HighwayHash state: v0 in w[0..3], v1 in w[4..7], mul0 in w[8..11], mul1 in
// w[12..15].

typedef uint32x4_t W;
typedef uint64x2_t D;

#define SPLIT(a, b, op) op(vreinterpretq_u32_u64(a), vreinterpretq_u32_u64(b))
#define ZIP(x) vreinterpretq_u64_u8(vqtbl1q_u8(vreinterpretq_u8_u64(x), zip))
#define KEEP(x) __asm__("" : "+w"(x)) // keeps clang from regrouping additions

static const uint8_t zipper[16] = {3, 12, 2, 5, 14, 1, 15, 0, 11, 4, 10, 13, 9, 6, 8, 7};

#define LOAD_STATE                                                   \
  uint8x16_t zip = vld1q_u8(zipper);                                 \
  D v00 = vld1q_u64(w), v01 = vld1q_u64(w + 2);                      \
  D v10 = vld1q_u64(w + 4), v11 = vld1q_u64(w + 6);                  \
  D m00 = vld1q_u64(w + 8), m01 = vld1q_u64(w + 10);                 \
  D m10 = vld1q_u64(w + 12), m11 = vld1q_u64(w + 14)

#define STORE_STATE                                                  \
  vst1q_u64(w, v00), vst1q_u64(w + 2, v01);                          \
  vst1q_u64(w + 4, v10), vst1q_u64(w + 6, v11);                      \
  vst1q_u64(w + 8, m00), vst1q_u64(w + 10, m01);                     \
  vst1q_u64(w + 12, m10), vst1q_u64(w + 14, m11)

// One round without the addition of the message and of zipper(v0) to v1:
//   v1 += mul0 (the message is already in v1)
//   mul0 ^= lo32(v1) * hi32(v0); v0 += mul1; mul1 ^= lo32(v0) * hi32(v1)
//   v0 += zipper(v1)
// A multiply followed by a simple vector instruction costs three extra cycles,
// so mul0 is always the last operand to arrive and is added last.
#define ROUND                                                        \
  KEEP(v10);                                                         \
  KEEP(v11);                                                         \
  v10 = vaddq_u64(v10, m00);                                         \
  v11 = vaddq_u64(v11, m01);                                         \
  W l1 = SPLIT(v10, v11, vuzp1q_u32);                                \
  W h0 = SPLIT(v00, v01, vuzp2q_u32);                                \
  D p0 = vmull_u32(vget_low_u32(l1), vget_low_u32(h0));              \
  D p1 = vmull_high_u32(l1, h0);                                     \
  m00 = veorq_u64(m00, p0);                                          \
  m01 = veorq_u64(m01, p1);                                          \
  v00 = vaddq_u64(v00, m10);                                         \
  v01 = vaddq_u64(v01, m11);                                         \
  KEEP(v00);                                                         \
  KEEP(v01);                                                         \
  W l0 = SPLIT(v00, v01, vuzp1q_u32);                                \
  W h1 = SPLIT(v10, v11, vuzp2q_u32);                                \
  D q0 = vmull_u32(vget_low_u32(l0), vget_low_u32(h1));              \
  D q1 = vmull_high_u32(l0, h1);                                     \
  m10 = veorq_u64(m10, q0);                                          \
  m11 = veorq_u64(m11, q1);                                          \
  D z0 = ZIP(v10), z1 = ZIP(v11);                                    \
  v00 = vaddq_u64(v00, z0);                                          \
  v01 = vaddq_u64(v01, z1)
