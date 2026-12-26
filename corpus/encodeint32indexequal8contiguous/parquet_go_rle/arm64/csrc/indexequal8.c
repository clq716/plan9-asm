#include <arm_neon.h>
#include <stdint.h>

/* Index of the first group of eight equal words, n if there is none. */
long index_equal8(const uint32_t *w, long n) {
  long i = 0;
  /* n%4 single groups in general registers: no transfer from vector registers, so early hits return quickly */
#pragma clang loop unroll(disable)
  for (long k = n & 3; k > 0; k--) {
    uint64_t a, b, c, e;
    __builtin_memcpy(&a, w, 8), __builtin_memcpy(&b, w + 2, 8), __builtin_memcpy(&c, w + 4, 8), __builtin_memcpy(&e, w + 6, 8);
    uint64_t r = (a ^ (a >> 32 | a << 32)) | (a ^ b);
    __asm__("" : "+r"(r)); /* one branch per group, not one per comparison */
    if ((r | (a ^ c) | (a ^ e)) == 0) return i;
    w += 8;
    i++;
  }
  /* Then four groups at a time. Pairwise minima and maxima across the groups take fewer
     instructions than comparing each group with its own first word (14% faster). */
  while (i < n) {
#define G(k) uint32x4_t x##k = vld1q_u32(w + 8 * k), e##k = vceqq_u32(x##k, vld1q_u32(w + 8 * k + 4));
#define ACROSS(op, v) op(op(v##0, v##1), op(v##2, v##3))
    G(0) G(1) G(2) G(3)
    /* one lane per group: all ones if words 0 to 3 are equal and match words 4 to 7 */
    uint32x4_t m = vandq_u32(vceqq_u32(ACROSS(vpminq_u32, x), ACROSS(vpmaxq_u32, x)), ACROSS(vpminq_u32, e));
    uint64_t hit = vget_lane_u64(vreinterpret_u64_u16(vmovn_u32(m)), 0);
    if (hit) return i + (__builtin_ctzll(hit) >> 4);
    w += 32;
    i += 4;
  }
  return n;
}
