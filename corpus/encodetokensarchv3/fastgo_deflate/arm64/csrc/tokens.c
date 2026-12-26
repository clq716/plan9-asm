// Deflate token encoder. Three steps work on blocks of eight tokens: scalar code looks up the
// codes, NEON joins literal/length code, distance code and extra bits of each token and then two
// tokens to one value of up to 56 bits, scalar code appends these values to the output. Each
// iteration does the last step for one block, the second for the next one and the first for the
// one after that, so that they do not wait for each other. If two tokens are too long together,
// their block is appended token by token.
#include <arm_neon.h>
#include <stdint.h>

typedef struct {
	uint8_t *output;
	long len, cap;
	long idx;
	uint64_t bits;
	long bit_len;
} bitbuf;

typedef struct {
	uint8_t *out;
	uint64_t bits;
	uint64_t used; // 0 to 7
} state;

typedef struct {
	uint32_t lit[8], dist[8];
} entries;

typedef struct {
	uint64_t code, len;
} value;

typedef struct {
	uint32x4_t lit, lit_len, dist, len; // dist includes the extra bits
} codes;

#define INLINE static inline __attribute__((always_inline))

// append writes four values of up to 56 bits. Every value stores 8 bytes.
INLINE state append(state s, const value *v) {
#pragma clang loop unroll(full)
	for (int k = 0; k < 4; k++) {
		s.bits |= v[k].code << s.used;
		s.used += v[k].len;
		*(uint64_t *)s.out = s.bits;
		s.out += s.used >> 3;
		s.bits >>= s.used & 56;
		s.used &= 7;
	}
	return s;
}

INLINE void lookup(const uint32_t *hist, const uint32_t *t, entries *e) {
	const uint32_t *lits = hist + 31;
#pragma clang loop unroll(full)
	for (long i = 0; i < 8; i += 4) {
		uint64_t a = *(const uint64_t *)(t + i), b = *(const uint64_t *)(t + i + 2);
		*(uint64_t *)(e->lit + i) = lits[a & 0x3ff] | (uint64_t)lits[a >> 32 & 0x3ff] << 32;
		*(uint64_t *)(e->lit + i + 2) = lits[b & 0x3ff] | (uint64_t)lits[b >> 32 & 0x3ff] << 32;
		*(uint64_t *)(e->dist + i) = hist[a >> 10 & 0x1ff] | (uint64_t)hist[a >> 42 & 0x1ff] << 32;
		*(uint64_t *)(e->dist + i + 2) = hist[b >> 10 & 0x1ff] | (uint64_t)hist[b >> 42 & 0x1ff] << 32;
	}
}

INLINE codes split(const uint32_t *t, const entries *e, int i) {
	uint32x4_t l = vld1q_u32(e->lit + i), d = vld1q_u32(e->dist + i);
	codes c;
	c.lit_len = vshrq_n_u32(l, 24);
	c.lit = vbicq_u32(l, vdupq_n_u32(0xff000000));
	c.dist = vandq_u32(d, vdupq_n_u32(0xffff));
	c.dist = vorrq_u32(c.dist, vshlq_u32(vshrq_n_u32(vld1q_u32(t + i), 19), vreinterpretq_s32_u32(vshrq_n_u32(d, 24))));
	c.len = vdotq_u32(c.lit_len, vreinterpretq_u8_u32(d), vreinterpretq_u8_u32(vdupq_n_u32(0x01010000)));
	return c;
}

// pairs joins two tokens each and returns their lengths.
INLINE uint64x2_t pairs(codes c, value *out) {
	uint64x2_t v = vreinterpretq_u64_u32(vorrq_u32(c.lit, vshlq_u32(c.dist, vreinterpretq_s32_u32(c.lit_len))));
	// the shift count is the low byte of each element
	uint64x2_t high = vshlq_u64(vshrq_n_u64(v, 32), vreinterpretq_s64_u32(c.len));
	uint64x2x2_t r = {{vorrq_u64(vandq_u64(v, vdupq_n_u64(0xffffffff)), high), vpaddlq_u32(c.len)}};
	vst2q_u64((uint64_t *)out, r);
	return r.val[1];
}

// join does this for a block. The result is not zero if a token has more than 32 or two have more than 56 bits.
INLINE uint32x4_t join(const uint32_t *t, const entries *e, value *out) {
	codes a = split(t, e, 0), b = split(t, e, 4);
	uint64x2_t la = pairs(a, out), lb = pairs(b, out + 2);
	uint32x4_t one = vmaxq_u32(a.len, b.len), two = vmaxq_u32(vreinterpretq_u32_u64(la), vreinterpretq_u32_u64(lb));
	return vorrq_u32(vcgtq_u32(one, vdupq_n_u32(32)), vcgtq_u32(two, vdupq_n_u32(56)));
}

INLINE void singles(codes c, value *out) {
	uint64x2x2_t a, b;
	a.val[0] = vshlq_u64(vmovl_u32(vget_low_u32(c.dist)), vreinterpretq_s64_u64(vmovl_u32(vget_low_u32(c.lit_len))));
	b.val[0] = vshlq_u64(vmovl_high_u32(c.dist), vreinterpretq_s64_u64(vmovl_high_u32(c.lit_len)));
	a.val[0] = vaddw_u32(a.val[0], vget_low_u32(c.lit));
	b.val[0] = vaddw_high_u32(b.val[0], c.lit);
	a.val[1] = vmovl_u32(vget_low_u32(c.len));
	b.val[1] = vmovl_high_u32(c.len);
	vst2q_u64((uint64_t *)out, a);
	vst2q_u64((uint64_t *)(out + 2), b);
}

// hist: 31 distance codes (bits 0-15 code, 16-23 number of extra bits, 24-31 length), then the
// literal/length codes (bits 0-23 code, 24-31 length).
long encode_tokens(const uint32_t *hist, const uint32_t *tokens, long n, bitbuf *b) {
	if (b->len <= RESERVE || n <= MIN_TOKENS)
		return 0;
	uint8_t *end = b->output + b->len;
	state s = {b->output + b->idx, b->bits, b->bit_len};
	const uint32_t *t = tokens;
	const uint32_t *stop = t + ((n - GROUP) & -GROUP); // at least one block follows

	entries e[2];
	value v[2][4];
	lookup(hist, t, &e[0]);
	uint32x4_t bad = join(t, &e[0], v[0]);
	lookup(hist, t + 8, &e[1]);
	for (;;) {
#pragma clang loop unroll(full)
		for (int i = 0; i < 2; i++) {
			if (i % (GROUP / 8) == 0 && __builtin_expect(s.out > end - (7 * GROUP + 1), 0))
				goto careful;
			if (__builtin_expect(vmaxvq_u32(bad) != 0, 0)) {
				value first[4];
				singles(split(t, &e[i], 0), first);
				singles(split(t, &e[i], 4), v[i]);
				s = append(s, first);
			}
			s = append(s, v[i]);
			t += 8;
			if ((GROUP == 8 || i == 1) && t == stop)
				goto done;
			bad = join(t, &e[i ^ 1], v[i ^ 1]);
			lookup(hist, t + 8, &e[i]);
		}
	}

careful: // Close to the end of the output: do not write behind it.
#pragma clang loop unroll(disable)
	while (t < stop && s.out <= end - RESERVE) {
#pragma clang loop unroll(disable)
		for (const uint32_t *next = t + GROUP; t < next; t++) {
			uint32_t lit = hist[31 + (*t & 0x3ff)], dist = hist[*t >> 10 & 0x1ff], dist_len = dist >> 24;
			uint64_t c = (dist & 0xffff) | *t >> 19 << dist_len;
			uint64_t after = s.used + (lit >> 24) + dist_len + (uint8_t)(dist >> 16);
			uint64_t v = s.bits | ((lit & 0xffffff) | c << (lit >> 24)) << s.used;
			if ((long)(after >> 3) > end - s.out)
				goto done;
#pragma clang loop unroll(disable) vectorize(disable)
			for (s.used = after; s.used >= 8; s.used -= 8) {
				*s.out++ = v;
				v >>= 8;
			}
			s.bits = v;
		}
	}
done:
	b->bits = s.bits;
	b->bit_len = s.used;
	b->idx = s.out - b->output;
	return t - tokens;
}
