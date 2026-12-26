// Deflate literal encoder. Three steps work on blocks of 16 bytes: scalar code looks up the
// codes, NEON joins four codes to one value of up to 56 bits, scalar code appends these values
// to the output. Each iteration does the last step for one block, the second for the next one
// and the first for the one after that, so that they do not wait for each other. Blocks in which
// four codes have more than 56 bits together are appended with more care, those with more than
// 64 bits in pairs.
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
	uint32_t code[16]; // bits 0-23 code, 24-31 length
} entries;

typedef struct {
	uint64_t code, len;
} value;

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

// append_long does the same for up to 64 bits, which may reach into a ninth byte.
INLINE state append_long(state s, const value *v) {
#pragma clang loop unroll(full)
	for (int k = 0; k < 4; k++) {
		uint64_t low = s.bits | v[k].code << s.used, high = v[k].code >> 1 >> (63 - s.used);
		uint64_t used = s.used + v[k].len;
		*(uint64_t *)s.out = low;
		s.out += used >> 3;
		low >>= used & 56;
		s.bits = used & 64 ? high : low;
		s.used = used & 7;
	}
	return s;
}

INLINE void lookup(const uint32_t *table, const uint8_t *in, entries *e) {
#pragma clang loop unroll(full)
	for (long i = 0; i < 16; i += 8) {
		uint64_t a = *(const uint64_t *)(in + i);
#pragma clang loop unroll(full)
		for (long k = 0; k < 8; k += 2)
			*(uint64_t *)(e->code + i + k) = table[a >> 8 * k & 0xff] | (uint64_t)table[a >> (8 * k + 8) & 0xff] << 32;
	}
}

// pairs joins two codes each. The shift count is the low byte of each element.
INLINE uint64x2x2_t pairs(const uint32_t *e) {
	uint32x4_t v = vld1q_u32(e), len = vshrq_n_u32(v, 24);
	uint64x2_t c = vreinterpretq_u64_u32(vbicq_u32(v, vdupq_n_u32(0xff000000)));
	uint64x2_t high = vshlq_u64(vshrq_n_u64(c, 32), vreinterpretq_s64_u32(len));
	uint64x2x2_t r = {{vorrq_u64(vandq_u64(c, vdupq_n_u64(0xffffffff)), high), vpaddlq_u32(len)}};
	return r;
}

// fours joins four codes each and returns the lengths.
INLINE uint64x2_t fours(const uint32_t *e, value *out) {
	uint64x2x2_t a = pairs(e), b = pairs(e + 4), r;
	uint64x2_t len = vuzp1q_u64(a.val[1], b.val[1]);
	r.val[0] = vorrq_u64(vuzp1q_u64(a.val[0], b.val[0]), vshlq_u64(vuzp2q_u64(a.val[0], b.val[0]), vreinterpretq_s64_u64(len)));
	r.val[1] = vpaddq_u64(a.val[1], b.val[1]);
	vst2q_u64((uint64_t *)out, r);
	return r.val[1];
}

// join does this for a block and returns the greatest length.
INLINE uint32_t join(const entries *e, value *out) {
	uint64x2_t a = fours(e->code, out), b = fours(e->code + 8, out + 2);
	return vmaxvq_u32(vmaxq_u32(vreinterpretq_u32_u64(a), vreinterpretq_u32_u64(b)));
}

INLINE void join2(const uint32_t *e, value *out) {
	vst2q_u64((uint64_t *)out, pairs(e));
	vst2q_u64((uint64_t *)(out + 2), pairs(e + 4));
}

long encode_literals(const uint32_t *hist, const uint8_t *input, long n, bitbuf *b) {
	if (b->len <= 56 || n <= 32)
		return 0;
	const uint32_t *table = hist + 31;
	uint8_t *last = b->output + b->len - 56; // a block takes at most 48 bytes
	state s = {b->output + b->idx, b->bits, b->bit_len};
	const uint8_t *in = input, *stop = in + ((n - 16) & -16); // one block follows

	entries e[2];
	value v[2][4];
	lookup(table, in, &e[0]);
	uint32_t longest = join(&e[0], v[0]);
	lookup(table, in + 16, &e[1]);
	for (;;) {
#pragma clang loop unroll(full)
		for (int i = 0; i < 2; i++) {
			if (s.out > last)
				goto done;
			if (__builtin_expect(longest <= 56, 1)) {
				s = append(s, v[i]);
			} else if (__builtin_expect(longest <= 64, 1)) {
				s = append_long(s, v[i]);
			} else {
				value pair[4];
				join2(e[i].code, pair);
				s = append(s, pair);
				join2(e[i].code + 8, pair);
				s = append(s, pair);
			}
			in += 16;
			if (in == stop)
				goto done;
			longest = join(&e[i ^ 1], v[i ^ 1]);
			lookup(table, in + 16, &e[i]);
		}
	}
done:
	b->bits = s.bits;
	b->bit_len = s.used;
	b->idx = s.out - b->output;
	return in - input;
}
