/* Prefix sums of 32-bit integers, shared by decodeBlockInt32,
 * decodeByteArrayOffsets and decodeByteArrayLengths. */
#include <arm_neon.h>
#include <stdint.h>

typedef uint32x4_t V;

/* Fixes the order of additions: clang otherwise moves the carry into the
 * middle of the scan, which lengthens the chain between iterations. */
#define KEEP(v) __asm__("" : "+w"(v))
#define KEEPW(v) __asm__("" : "+r"(v))

/* Prefix sums of the four lanes. */
static inline V scan4(V x) {
  V z = vdupq_n_u32(0);
  x = vaddq_u32(x, vextq_u32(z, x, 3));
  return vaddq_u32(x, vextq_u32(z, x, 2));
}

/* Stores c + the prefix sums of x0..x3 and returns the last sum in every lane;
 * seen collects the OR of the sums at 3, 7, 11 and 15. Only the sums of 4 elements are scanned,
 * the others follow by subtracting the element after them: fewer operations
 * than scanning every vector. ST2 interleaves even and odd positions. */
static inline __attribute__((always_inline)) V scan16(uint32_t *out, V x0, V x1, V x2, V x3, V c, V *seen) {
  V p0 = vpaddq_u32(x0, x1), p1 = vpaddq_u32(x2, x3);
  V s4 = scan4(vpaddq_u32(p0, p1));
  KEEP(s4);
  s4 = vaddq_u32(s4, c);                            /* sums ending at 3, 7, 11, 15 */
  V s2 = vsubq_u32(s4, vuzp2q_u32(p0, p1));         /* 1, 5, 9, 13 */
  uint32x4x2_t a, b;                                /* even and odd positions */
  a.val[1] = vzip1q_u32(s2, s4);
  b.val[1] = vzip2q_u32(s2, s4);
  a.val[0] = vsubq_u32(a.val[1], vuzp2q_u32(x0, x1));
  b.val[0] = vsubq_u32(b.val[1], vuzp2q_u32(x2, x3));
  vst2q_u32(out, a);
  vst2q_u32(out + 8, b);
  *seen = vorrq_u32(*seen, s4);
  return vdupq_laneq_u32(s4, 3);
}
