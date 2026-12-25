#include <arm_neon.h>
#include <stdint.h>

/* dst[i] = dst[i] op src[i] for i < min(n, m), which is returned. cflags select the
 * operation: -DOP=0 copies src, -DOP=1 is AND, -DOP=2 is OR.
 *
 * Every length above 3 ends with a block that overlaps the one before it. All its
 * inputs are read before the first store, so no byte is combined twice, dst may equal
 * src, and dst may also overlap src from below. */
#if OP == 0
#define GET(p, q) (q)
#define VGET(p, q) (q)
#elif OP == 1
#define GET(p, q) ((p) & (q))
#define VGET(p, q) vandq_u8(p, q)
#else
#define GET(p, q) ((p) | (q))
#define VGET(p, q) vorrq_u8(p, q)
#endif

typedef uint64_t __attribute__((aligned(1), may_alias)) u64;
typedef uint32_t __attribute__((aligned(1), may_alias)) u32;
#define V(at) VGET(vld1q_u8(dst + (at)), vld1q_u8(src + (at)))
#define S(T, at) GET(*(T *)(dst + (at)), *(const T *)(src + (at)))

long merge(uint8_t *dst, long n, const uint8_t *src, long m) {
  if (m < n) n = m;
  if (n >= 16) {
    if (n <= 32) {
      uint8x16_t a = V(0), b = V(n - 16);
      vst1q_u8(dst, a);
      vst1q_u8(dst + n - 16, b);
      return n;
    }
    uint8x16_t e0 = V(n - 32), e1 = V(n - 16);
    if (n <= 64) {
      uint8x16_t a = V(0), b = V(16);
      vst1q_u8(dst, a);
      vst1q_u8(dst + 16, b);
    } else {
      uint8x16_t d0 = V(n - 64), d1 = V(n - 48);
      uint8_t *last = dst + n - 64;
      do {
        uint8x16_t a = V(0), b = V(16), c = V(32), d = V(48);
        src += 64;
        vst1q_u8(dst, a);
        vst1q_u8(dst + 16, b);
        vst1q_u8(dst + 32, c);
        vst1q_u8(dst + 48, d);
        dst += 64;
      } while (dst < last);
      vst1q_u8(last, d0);
      vst1q_u8(last + 16, d1);
      vst1q_u8(last + 32, e0);
      vst1q_u8(last + 48, e1);
      return n;
    }
    vst1q_u8(dst + n - 32, e0);
    vst1q_u8(dst + n - 16, e1);
    return n;
  }
  if (n >= 8) {
    uint64_t a = S(u64, 0), b = S(u64, n - 8);
    *(u64 *)dst = a;
    *(u64 *)(dst + n - 8) = b;
  } else if (n >= 4) {
    uint32_t a = S(u32, 0), b = S(u32, n - 4);
    *(u32 *)dst = a;
    *(u32 *)(dst + n - 4) = b;
  } else if (n > 0) { /* first, middle and last byte */
    uint8_t a = S(uint8_t, 0), b = S(uint8_t, n >> 1), c = S(uint8_t, n - 1);
    dst[0] = a;
    dst[n >> 1] = b;
    dst[n - 1] = c;
  }
  return n;
}
