#include <arm_neon.h>
#include <stdint.h>

typedef uint64_t u64;
typedef uint64_t __attribute__((aligned(1), may_alias)) w64;
typedef uint32_t __attribute__((aligned(1), may_alias)) w32;
typedef uint16_t __attribute__((aligned(1), may_alias)) w16;
#define LD8(p) (*(const w64 *)(p))
#define LD4(p) (*(const w32 *)(p))
#define LD2(p) (*(const w16 *)(p))
#define Q(p) vreinterpretq_u32_u8(vld1q_u8(p))

static const uint8_t slide[32] = {0,  1,  2,  3,  4,  5,  6,  7,  8,  9,  10, 11, 12, 13, 14, 15,
                                  16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31};

uint16_t checksum(const uint8_t *p, long n, uint16_t initial) {
  u64 s = __builtin_bswap16(initial);
  if (n < 16) {
    unsigned long long c = 0;
    u64 a = 0, b = 0;
    if (n >= 8) {
      a = LD8(p), b = LD8(p + n - 8) >> 1 >> (127 - 8 * n);
    } else if (n >= 4) {
      a = LD4(p), b = (u64)LD4(p + n - 4) >> (64 - 8 * n);
    } else {
      if (n & 2) a = LD2(p), p += 2;
      if (n & 1) b = *p;
    }
    s = __builtin_addcll(s, a, c, &c);
    s = __builtin_addcll(s, b, c, &c);
    s += c;
  } else {
    uint64x2_t s0 = vdupq_n_u64(0), s1 = s0;
    if (n >= 128) {
      uint64x2_t s2 = s0, s3 = s0, s4 = s0, s5 = s0, s6 = s0, s7 = s0;
      do {
        s0 = vpadalq_u32(s0, Q(p)), s1 = vpadalq_u32(s1, Q(p + 16));
        s2 = vpadalq_u32(s2, Q(p + 32)), s3 = vpadalq_u32(s3, Q(p + 48));
        s4 = vpadalq_u32(s4, Q(p + 64)), s5 = vpadalq_u32(s5, Q(p + 80));
        s6 = vpadalq_u32(s6, Q(p + 96)), s7 = vpadalq_u32(s7, Q(p + 112));
        p += 128, n -= 128;
      } while (n >= 128);
      s0 = vaddq_u64(vaddq_u64(s0, s1), vaddq_u64(s2, s3));
      s1 = vaddq_u64(vaddq_u64(s4, s5), vaddq_u64(s6, s7));
    }
    if (n & 64) {
      s0 = vpadalq_u32(vpadalq_u32(s0, Q(p)), Q(p + 16));
      s1 = vpadalq_u32(vpadalq_u32(s1, Q(p + 32)), Q(p + 48));
      p += 64;
    }
    if (n & 32) s0 = vpadalq_u32(s0, Q(p)), s1 = vpadalq_u32(s1, Q(p + 16)), p += 32;
    if (n & 16) s0 = vpadalq_u32(s0, Q(p)), p += 16;
    // The last n % 16 bytes: the 16 bytes that end there, moved to the front.
    long r = n & 15;
    uint8x16_t t = vqtbl1q_u8(vld1q_u8(p + r - 16), vld1q_u8(slide + 16 - r));
    s1 = vpadalq_u32(s1, vreinterpretq_u32_u8(t));
    s += vaddvq_u64(vaddq_u64(s0, s1));
  }
  // End-around carry: the upper half of x + rotate(x) is hi + lo + carry.
  s = (s + (s >> 32 | s << 32)) >> 32;
  uint32_t w = s;
  w = (w + (w >> 16 | w << 16)) >> 16;
  return __builtin_bswap16(w);
}
