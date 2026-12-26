#include <arm_neon.h>
#include <stdint.h>

#define NOUNROLL _Pragma("clang loop unroll(disable) vectorize(disable)")
#define ALWAYS static inline __attribute__((always_inline))

// Shift counts for USHL, which reads only the low byte of each lane and shifts
// right when it is negative. d is the number of unused bits per value.
typedef struct { int8_t a[16], b[16], c[16], d[16], e[16], f[16]; } row;

#define R16(...) {__VA_ARGS__}
#define B2(x, y) {x, y, x, y, x, y, x, y, x, y, x, y, x, y, x, y}
#define B4(x, y) {x, 0, y, 0, x, 0, y, 0, x, 0, y, 0, x, 0, y, 0}
#define B8(x, y) {x, 0, 0, 0, y, 0, 0, 0, x, 0, 0, 0, y, 0, 0, 0}
#define IDX(w, i) ((i) < (w) ? (i) : (i) < 2 * (w) ? 8 + (i) - (w) : -1)
#define TBL(w) {IDX(w, 0), IDX(w, 1), IDX(w, 2), IDX(w, 3), IDX(w, 4), IDX(w, 5), IDX(w, 6), IDX(w, 7), \
	IDX(w, 8), IDX(w, 9), IDX(w, 10), IDX(w, 11), IDX(w, 12), IDX(w, 13), IDX(w, 14), IDX(w, 15)}
// widths 1..8 work on bytes, f moves the two results of w bytes together
#define NARROW(w) {B2(8 - w, 8 - w), B2(0, w - 8), B4(8 - w, w - 8), B8(16 - 2 * w, 2 * w - 16), B8(4 * w - 32, 0), TBL(w)}
// widths 9..16 work on halfwords
#define WIDE(w) {B4(16 - w, 16 - w), B4(0, w - 16), B8(16 - w, w - 16), B8(2 * w - 32, 0), B8(6 * w - 32, 0), B8(6 * w - 96, 0)}

#define SHL8(x, k) vshlq_u8(x, k)
#define SHL16(x, k) vreinterpretq_u8_u16(vshlq_u16(vreinterpretq_u16_u8(x), vreinterpretq_s16_s8(k)))
#define SHL32(x, k) vreinterpretq_u8_u32(vshlq_u32(vreinterpretq_u32_u8(x), vreinterpretq_s32_s8(k)))
#define SHL64(x, k) vreinterpretq_u8_u64(vshlq_u64(vreinterpretq_u64_u8(x), vreinterpretq_s64_s8(k)))

// The low w bits of 16 bytes, packed into the low w bytes of each half. Every
// step moves neighbours against the boundary between them.
ALWAYS uint8x16_t pack_bytes(uint8x16_t x, int8x16_t a, int8x16_t b, int8x16_t c, int8x16_t d, int8x16_t e)
{
	x = SHL8(x, a);
	x = SHL8(x, b);
	x = SHL16(x, c);
	x = SHL32(x, d);
	return SHL64(x, e);
}
