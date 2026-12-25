#include <arm_neon.h>
#include <stdint.h>

/* Copies src to dst and replaces the bytes selected by two nibble tables with
 * the sequences of seqs: the text in the low bytes, its length in the top byte.
 * It stops at a byte whose sequence is 0, after a replacement that leaves fewer
 * than 32 bytes, or when fewer than 32 bytes are left at a multiple of 32.
 *
 * Whole blocks are copied before they are examined; behind each replacement the
 * rest of the block is copied again.
 *
 * With -DUTF8 blocks that are not ASCII are validated with the three lookups of
 * "Validating UTF-8 In Less Than One Instruction Per Byte" (Keiser, Lemire,
 * 2020). The place where it stops depends on blocks of 32 bytes: it is the start
 * of the character that the block before leaves open, or else the first byte of
 * the block that is not ASCII. The sequence of such a byte is 0, so its bit in
 * the mask of the replacements ends the loop there. */
typedef struct {
  long consumed, written;
} result;

typedef struct {
  uint8x16_t lo, hi, k15, weights;
#ifdef UTF8
  uint8x16_t t1, t2, t3;
#endif
} consts;

static const uint8_t weights[16] = {1, 2, 4, 8, 16, 32, 64, 128, 1, 2, 4, 8, 16, 32, 64, 128};

#define LD(k) vld1q_u8(s + 16 * (k))
#define ST(k, v) vst1q_u8(d + 16 * (k), v)
#define OR4(a, b, c, d) vorrq_u8(vorrq_u8(a, b), vorrq_u8(c, d))

typedef struct {
  uint8x16_t v, l, h; /* the bytes and their nibbles */
} text;

static inline text split(uint8x16_t v, const consts *c) {
  return (text){v, vandq_u8(v, c->k15), vshrq_n_u8(v, 4)};
}

/* not zero for every byte that needs a replacement */
static inline uint8x16_t hit(text t, const consts *c) {
  return vandq_u8(vqtbl1q_u8(c->lo, t.l), vqtbl1q_u8(c->hi, t.h));
}

/* the weight of its bit for every byte that is not zero */
static inline uint8x16_t weigh(uint8x16_t a, const consts *c) { return vandq_u8(vtstq_u8(a, a), c->weights); }

/* one bit per byte that is not zero */
static inline uint64_t bits64(uint8x16_t a, uint8x16_t b, uint8x16_t e, uint8x16_t f, const consts *c) {
  uint8x16_t m = vpaddq_u8(vpaddq_u8(weigh(a, c), weigh(b, c)), vpaddq_u8(weigh(e, c), weigh(f, c)));
  return vgetq_lane_u64(vreinterpretq_u64_u8(vpaddq_u8(m, m)), 0);
}
static inline uint32_t bits32(uint8x16_t a, uint8x16_t b, const consts *c) {
  uint8x16_t m = vpaddq_u8(weigh(a, c), weigh(b, c));
  m = vpaddq_u8(m, m);
  return vgetq_lane_u32(vreinterpretq_u32_u8(vpaddq_u8(m, m)), 0);
}

static inline void copy32(uint8_t *d, const uint8_t *s) {
  uint8x16_t a = LD(0), b = LD(1);
  ST(0, a);
  ST(1, b);
}

#ifdef UTF8
#define BEFORE(k) vextq_u8(p.v, t.v, 16 - k)

/* the errors of the characters that end or break in t; p is the text before it */
static inline uint8x16_t errors(text p, text t, const consts *c) {
  uint8x16_t l1 = vextq_u8(p.l, t.l, 15), h1 = vextq_u8(p.h, t.h, 15);
  uint8x16_t e = vandq_u8(vandq_u8(vqtbl1q_u8(c->t1, h1), vqtbl1q_u8(c->t2, l1)), vqtbl1q_u8(c->t3, t.h));
  /* bytes 3 and 4 must be continuation bytes: the top bit is set from e0 and f0 */
  uint8x16_t must = vorrq_u8(vqsubq_u8(BEFORE(2), vdupq_n_u8(0x60)), vqsubq_u8(BEFORE(3), vdupq_n_u8(0x70)));
  return veorq_u8(e, vandq_u8(must, vdupq_n_u8(0x80)));
}

/* the bytes two places after e2, with which U+2028 and U+2029 may end */
static inline uint8x16_t suspect(text p, text t) { return vceqq_u8(BEFORE(2), vdupq_n_u8(0xe2)); }

/* the last bytes of U+2028 and U+2029: e2 80 a8 and e2 80 a9 */
static inline uint8x16_t separator(text p, text t) {
  return vandq_u8(vandq_u8(suspect(p, t), vceqq_u8(BEFORE(1), vdupq_n_u8(0x80))),
                  vceqq_u8(vandq_u8(t.v, vdupq_n_u8(0xfe)), vdupq_n_u8(0xa8)));
}

/* the lowest bit of the bytes of a block that are not ASCII */
static inline uint32_t first_high(text a, text b, const consts *c) {
  uint8x16_t top = vdupq_n_u8(0x80);
  uint32_t high = bits32(vandq_u8(a.v, top), vandq_u8(b.v, top), c);
  return high & -high;
}

/* how many bytes before s belong to a character that is not complete there */
static inline long open(const uint8_t *s) {
  if (s[-1] >= 0xc0) return 1;
  if (s[-2] >= 0xe0) return 2;
  if (s[-3] >= 0xf0) return 3;
  return 0;
}

result escape(uint8_t *d, const uint8_t *s, long n, const uint8_t *tables, const uint64_t *seqs, const uint8_t *utf8) {
  consts c = {vld1q_u8(tables), vld1q_u8(tables + 16), vdupq_n_u8(15), vld1q_u8(weights),
              vld1q_u8(utf8), vld1q_u8(utf8 + 16), vld1q_u8(utf8 + 32)};
  _Bool wide = 0; /* the text before may end with an open character */
  text prev;
#else
result escape(uint8_t *d, const uint8_t *s, long n, const uint8_t *tables, const uint64_t *seqs) {
  consts c = {vld1q_u8(tables), vld1q_u8(tables + 16), vdupq_n_u8(15), vld1q_u8(weights)};
#endif
  const uint8_t *s0 = s, *d0 = d, *end = s + n, *next;
  uint64_t mask;

ascii:
  while (end - s >= 64) {
    uint8x16_t v0 = LD(0), v1 = LD(1), v2 = LD(2), v3 = LD(3);
    ST(0, v0);
    ST(1, v1);
    ST(2, v2);
    ST(3, v3);
#ifdef UTF8
    if (vmaxvq_u8(OR4(v0, v1, v2, v3)) > 0x7f) goto first;
#endif
    mask = bits64(hit(split(v0, &c), &c), hit(split(v1, &c), &c), hit(split(v2, &c), &c), hit(split(v3, &c), &c), &c);
    next = s + 64;
    if (mask) goto replace;
    s += 64;
    d += 64;
  }
  if (end - s < 32) goto done;
  {
    uint8x16_t v0 = LD(0), v1 = LD(1);
    ST(0, v0);
    ST(1, v1);
#ifdef UTF8
    if (vmaxvq_u8(vorrq_u8(v0, v1)) > 0x7f) goto first;
#endif
    mask = bits32(hit(split(v0, &c), &c), hit(split(v1, &c), &c), &c);
    next = s + 32;
    if (mask) goto replace;
    s += 32;
    d += 32;
    goto done;
  }

#ifdef UTF8
first:
  prev = (text){vdupq_n_u8(0), vdupq_n_u8(0), vdupq_n_u8(0)};
utf8:
  while (end - s >= 64) {
    text t0 = split(LD(0), &c), t1 = split(LD(1), &c), t2 = split(LD(2), &c), t3 = split(LD(3), &c);
    ST(0, t0.v);
    ST(1, t1.v);
    ST(2, t2.v);
    ST(3, t3.v);
    uint8x16_t r0 = hit(t0, &c), r1 = hit(t1, &c), r2 = hit(t2, &c), r3 = hit(t3, &c);
    uint8x16_t bad0 = vorrq_u8(errors(prev, t0, &c), errors(t0, t1, &c));
    uint8x16_t bad1 = vorrq_u8(errors(t1, t2, &c), errors(t2, t3, &c));
    uint8x16_t e2 = OR4(suspect(prev, t0), suspect(t0, t1), suspect(t1, t2), suspect(t2, t3));
    _Bool high = vmaxvq_u8(OR4(t0.v, t1.v, t2.v, t3.v)) > 0x7f;
    if (vmaxvq_u8(vorrq_u8(OR4(r0, r1, r2, r3), vorrq_u8(vorrq_u8(bad0, bad1), e2)))) {
      mask = bits64(r0, r1, r2, r3, &c);
      if (vmaxvq_u8(vorrq_u8(bad0, vorrq_u8(separator(prev, t0), separator(t0, t1))))) {
        if (wide && open(s)) goto cut;
        mask |= first_high(t0, t1, &c);
      } else if (vmaxvq_u8(vorrq_u8(bad1, vorrq_u8(separator(t1, t2), separator(t2, t3))))) {
        uint64_t k = open(s + 32);
        mask |= (k ? 1ull << 32 >> k : (uint64_t)first_high(t2, t3, &c) << 32);
      }
      prev = t3;
      wide = high;
      next = s + 64;
      if (mask) goto replace;
    }
    prev = t3;
    wide = high;
    s += 64;
    d += 64;
    if (!wide) goto ascii;
  }
  if (end - s >= 32) {
    text t0 = split(LD(0), &c), t1 = split(LD(1), &c);
    ST(0, t0.v);
    ST(1, t1.v);
    mask = bits32(hit(t0, &c), hit(t1, &c), &c);
    uint8x16_t bad = vorrq_u8(vorrq_u8(errors(prev, t0, &c), errors(t0, t1, &c)),
                              vorrq_u8(separator(prev, t0), separator(t0, t1)));
    if (vmaxvq_u8(bad)) {
      if (wide && open(s)) goto cut;
      mask |= first_high(t0, t1, &c);
    }
    next = s + 32;
    wide = 1; /* or ASCII, which leaves nothing open */
    if (mask) goto replace;
    s += 32;
    d += 32;
  }
cut: {
    /* leave out a character that the last block left open; at least one block is
     * done here */
    long k = open(s);
    s -= k;
    d -= k;
  }
  goto done;
#endif

replace: {
    const uint8_t *block = s;
    long gap;
    do {
      gap = block + __builtin_ctzll(mask) - s;
      if (__builtin_expect(gap > 32, 0)) {
        __asm__ volatile(""); /* keeps the rare copy out of line, which is much faster */
        copy32(d + gap - 32, s + gap - 32);
      }
      s += gap;
      d += gap;
      uint64_t seq = seqs[*s];
      if (!seq) goto done;
      *(uint64_t *)d = seq;
      d += seq >> 56;
      s++;
      if (end - s < 32) goto done;
      copy32(d, s);
      mask &= mask - 1;
    } while (mask);
    gap = next - s;
    if (gap > 32) copy32(d + gap - 32, s + gap - 32);
    s = next;
    d += gap;
#ifdef UTF8
    if (wide) goto utf8;
#endif
    goto ascii;
  }
done:
  return (result){s - s0, d - d0};
}
