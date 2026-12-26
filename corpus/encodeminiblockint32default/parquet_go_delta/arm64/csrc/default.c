#include "rows.h"

#ifndef T
#define T 32
#endif

// Two overlapping vectors cover each piece of the output: one from its first
// byte, one up to its last byte. Each is the OR of four or more 64-bit fields
// moved to their place by USHL; counts of 64 and more in either direction give 0.
// The second vector is stored last and holds everything from the third field on,
// so the first one leaves out what the fourth field would add.
#define CL(x) ((x) > 64 ? 64 : (x) < -64 ? -64 : (int8_t)(x))

// Four fields of q = 32..64 bits, stored in the middle of 64-bit lanes: field j
// starts at bit s = 32-q/2. o is the first bit of the 64-bit result lane.
#define SH(q, j, o) CL((j) * (q) - (32 - (q) / 2) - (o))
#define FE(q) { \
	SH(q, 0, 0), SH(q, 1, 0), SH(q, 0, 4 * (q) - 128), SH(q, 1, 4 * (q) - 128), SH(q, 2, 4 * (q) - 128), 0, 0, 0, \
	SH(q, 1, 64), SH(q, 2, 64), SH(q, 1, 4 * (q) - 64), SH(q, 2, 4 * (q) - 64), SH(q, 3, 4 * (q) - 64), 0, 0, 0}

typedef struct { int8_t a[16], b[16], c[16], fe[16]; } prow;

#define ID4(w, i) ((i) < 4 * (w) ? (i) / (w) * 8 + (i) % (w) : -1)
#define TINY(w) {B2(8 - w, 0), B4(8 - w, w - 8), B8(16 - 2 * w, 2 * w - 16), \
	{ID4(w, 0), ID4(w, 1), ID4(w, 2), ID4(w, 3), ID4(w, 4), ID4(w, 5), ID4(w, 6), ID4(w, 7), \
	ID4(w, 8), ID4(w, 9), ID4(w, 10), ID4(w, 11), ID4(w, 12), ID4(w, 13), ID4(w, 14), ID4(w, 15)}}
#define P8(w) {B2(8 - w, 0), B4(8 - w, w - 8), B8(16 - 2 * w, 2 * w - 16), FE(8 * w)}
#define P16(w) {B4(16 - w, 0), B8(16 - w, w - 16), {0}, FE(4 * w)}
#define P32(w) {B8(32 - w, 0), {0}, {0}, FE(2 * w)}

static const prow rows[33] __attribute__((aligned(64))) = {
	{{0}}, TINY(1), TINY(2), TINY(3), P8(4), P8(5), P8(6), P8(7), P8(8),
	P16(9), P16(10), P16(11), P16(12), P16(13), P16(14), P16(15), P16(16),
	P32(17), P32(18), P32(19), P32(20), P32(21), P32(22), P32(23), P32(24),
	P32(25), P32(26), P32(27), P32(28), P32(29), P32(30), P32(31), P32(32),
};

#if T == 64
#define STEP 8
#define GET(s, i) vreinterpretq_u8_u32(vuzp1q_u32(vld1q_u32(s + 8 * (i)), vld1q_u32(s + 8 * (i) + 4)))
#else
#define STEP 4
#define GET(s, i) vreinterpretq_u8_u32(vld1q_u32(s + 4 * (i)))
#endif
#define UZP16(x, y) vreinterpretq_u8_u16(vuzp1q_u16(vreinterpretq_u16_u8(x), vreinterpretq_u16_u8(y)))
#define EXT8(x, y) vextq_u8(x, y, 8)
#define KEY(k, i) vreinterpretq_s8_u64(vshrq_n_u64(vreinterpretq_u64_s8(k), 8 * (i)))
#define OR vorrq_u8

typedef struct { int8x16_t k0, k1, k2, k3, k4; } keys;

ALWAYS keys unfold(const int8_t *p)
{
	int8x16_t k = vld1q_s8(p);
	return (keys){k, KEY(k, 1), KEY(k, 2), KEY(k, 3), KEY(k, 4)};
}

// ORs four fields into size bytes at dst
ALWAYS void put(uint8_t *dst, unsigned long size, uint8x16_t a, uint8x16_t b, keys k)
{
	uint8x16_t old0 = vld1q_u8(dst), old1 = vld1q_u8(dst + size - 16);
	uint8x16_t x = EXT8(a, b);
	uint8x16_t f = OR(SHL64(a, k.k0), SHL64(x, k.k1));
	uint8x16_t e = OR(OR(SHL64(a, k.k2), SHL64(x, k.k3)), SHL64(b, k.k4));
	vst1q_u8(dst, OR(old0, f));
	vst1q_u8(dst + size - 16, OR(old1, e));
}

#if T == 64
// Widths 33..64: eight values are two pieces of four. With an odd width they
// share a byte, s = 4 bits each, so both stores need the neighbour's bits.
#define S(w) ((w) % 2 * 4)
#define V(w, j, o) CL((j) * (w) - (o))
#define E0(w) (4 * (w) + S(w) - 128)
#define F1(w) (4 * (w) - S(w))
#define E1(w) (8 * (w) - 128)
#define BIG(w) {{ \
	V(w, 0, 0), V(w, 1, 0), V(w, 0, E0(w)), V(w, 1, E0(w)), V(w, 2, E0(w)), V(w, 3, E0(w)), 0, 0, \
	V(w, 1, 64), V(w, 2, 64), V(w, 1, E0(w) + 64), V(w, 2, E0(w) + 64), V(w, 3, E0(w) + 64), V(w, 4, E0(w) + 64), 0, 0}, { \
	V(w, 4, F1(w)), V(w, 5, F1(w)), V(w, 4, E1(w)), V(w, 5, E1(w)), V(w, 6, E1(w)), V(w, 3, F1(w)), 0, 0, \
	V(w, 5, F1(w) + 64), V(w, 6, F1(w) + 64), V(w, 5, E1(w) + 64), V(w, 6, E1(w) + 64), V(w, 7, E1(w) + 64), V(w, 4, F1(w) + 64), 0, 0}}

static const struct { int8_t p[16], q[16]; } big[32] __attribute__((aligned(32))) = {
	BIG(33), BIG(34), BIG(35), BIG(36), BIG(37), BIG(38), BIG(39), BIG(40),
	BIG(41), BIG(42), BIG(43), BIG(44), BIG(45), BIG(46), BIG(47), BIG(48),
	BIG(49), BIG(50), BIG(51), BIG(52), BIG(53), BIG(54), BIG(55), BIG(56),
	BIG(57), BIG(58), BIG(59), BIG(60), BIG(61), BIG(62), BIG(63), BIG(64),
};

ALWAYS void pack_big(uint8_t *dst, const uint8_t *src, unsigned long w)
{
	keys k = unfold(big[w - 33].p), l = unfold(big[w - 33].q);
	int8x16_t k5 = KEY(vld1q_s8(big[w - 33].p), 5), l5 = KEY(vld1q_s8(big[w - 33].q), 5);
	unsigned long mid = w >> 1, end0 = ((w + 1) >> 1) - 16;
	const uint8_t *stop = src + 256;
	NOUNROLL do {
		uint8x16_t a = vld1q_u8(src), b = vld1q_u8(src + 16), c = vld1q_u8(src + 32), d = vld1q_u8(src + 48);
		uint8x16_t o0 = vld1q_u8(dst), o1 = vld1q_u8(dst + end0), o2 = vld1q_u8(dst + mid), o3 = vld1q_u8(dst + w - 16);
		uint8x16_t x = EXT8(a, b), y = EXT8(b, c), z = EXT8(c, d);
		uint8x16_t f0 = OR(OR(SHL64(a, k.k0), SHL64(x, k.k1)), o0);
		uint8x16_t e0 = OR(OR(OR(SHL64(a, k.k2), SHL64(x, k.k3)), OR(SHL64(b, k.k4), SHL64(y, k5))), o1);
		uint8x16_t f1 = OR(OR(SHL64(c, l.k0), SHL64(z, l.k1)), OR(SHL64(y, l5), o2));
		uint8x16_t e1 = OR(OR(SHL64(c, l.k2), SHL64(z, l.k3)), OR(SHL64(d, l.k4), o3));
		vst1q_u8(dst, f0);
		vst1q_u8(dst + end0, e0);
		vst1q_u8(dst + mid, f1);
		vst1q_u8(dst + w - 16, e1);
		src += 64;
		dst += w;
	} while (src != stop);
}
#endif

// ORs 32 values below 2^w into exactly 4w bytes
void pack_or(uint8_t *dst, const uint32_t *src, unsigned long w)
{
#if T == 64
	if (w > 32) {
		pack_big(dst, (const uint8_t *)src, w);
		return;
	}
#endif
	const prow *r = rows + w;
	int8x16_t a = vld1q_s8(r->a), b = vld1q_s8(r->b), c = vld1q_s8(r->c);
	const uint32_t *stop = src + 32 * (T / 32);
	if (w > 16) {
		keys k = unfold(r->fe);
		NOUNROLL do {
			put(dst, w, SHL32(GET(src, 0), a), SHL32(GET(src, 1), a), k);
			src += 2 * STEP;
			dst += w;
		} while (src != stop);
		return;
	}
#define H(i) UZP16(GET(src, 2 * (i)), GET(src, 2 * (i) + 1))
	if (w > 8) {
		keys k = unfold(r->fe);
#define QUADS(i) SHL32(SHL16(H(i), a), b)
		NOUNROLL do {
			put(dst, 2 * w, QUADS(0), QUADS(1), k);
			src += 4 * STEP;
			dst += 2 * w;
		} while (src != stop);
		return;
	}
#define OCTS(i) SHL32(SHL16(SHL8(vuzp1q_u8(H(2 * (i)), H(2 * (i) + 1)), a), b), c)
	uint8x16_t x = OCTS(0), y = OCTS(1);
	if (w > 3) {
		put(dst, 4 * w, x, y, unfold(r->fe));
		return;
	}
	if (w == 0)
		return;
	int64x2_t s = vdupq_n_s64(4 * w - 32);
	uint8x16x2_t t = {{vreinterpretq_u8_u64(vshlq_u64(vreinterpretq_u64_u8(x), s)), vreinterpretq_u8_u64(vshlq_u64(vreinterpretq_u64_u8(y), s))}};
	uint32x4_t z = vreinterpretq_u32_u8(vqtbl2q_u8(t, vreinterpretq_u8_s8(vld1q_s8(r->fe))));
	uint32_t *out = (uint32_t *)dst;
	NOUNROLL do {
		*out++ |= vgetq_lane_u32(z, 0);
		z = vextq_u32(z, z, 1);
	} while (--w);
}
