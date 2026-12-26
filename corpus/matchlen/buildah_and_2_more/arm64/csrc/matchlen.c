#include <arm_sve.h>

// Position of the first differing byte, n if there is none. b has at least n bytes.
// Two single vectors serve the usual short matches. After them four vectors are tested per
// step (two chains of compares, each governed by the previous result), and the block with the
// difference or the end is resolved without branches: brkb keeps the lanes before the first
// lane that is not equal, brkpb carries this through the four vectors.
long matchlen_sve(const uint8_t *a, long n, const uint8_t *b, long bn) {
	const svbool_t all = svptrue_b8();
	const uint8_t *start = a;
	const long vl = svcntb();
	svbool_t p, g;
#pragma clang loop unroll(full)
	for (int k = 0; k < 2; k++) {
		p = svwhilelt_b8_s64(0, n);
		svbool_t ne = svcmpne_u8(p, svld1_u8(p, a), svld1_u8(p, b));
		if (__builtin_expect(svptest_any(all, ne), 0)) {
			return a - start + svcntp_b8(all, svbrkb_b_z(all, ne));
		}
		if (n <= vl) return a - start + n;
		a += vl, b += vl, n -= vl;
	}
	for (; n >= 4 * vl; n -= 4 * vl, a += 4 * vl, b += 4 * vl) {
		svbool_t e0 = svcmpeq(all, svld1(all, a), svld1(all, b));
		svbool_t e1 = svcmpeq(e0, svld1_vnum(all, a, 1), svld1_vnum(all, b, 1));
		svbool_t e2 = svcmpeq(all, svld1_vnum(all, a, 2), svld1_vnum(all, b, 2));
		svbool_t e3 = svcmpeq(e2, svld1_vnum(all, a, 3), svld1_vnum(all, b, 3));
		if (svptest_any(all, svnand_z(all, e1, e3))) break;
	}
	long r = a - start;
#define STEP(k, BREAK)                                               \
	p = svwhilelt_b8_s64(k * vl, n);                                 \
	p = svcmpeq(p, svld1_vnum(p, a, k), svld1_vnum(p, b, k));        \
	p = svnot_z(all, p); /* different, or behind the end */          \
	g = BREAK;                                                       \
	r += svcntp_b8(all, g);
	STEP(0L, svbrkb_z(all, p))
	STEP(1, svbrkpb_z(all, g, p))
	STEP(2, svbrkpb_z(all, g, p))
	STEP(3, svbrkpb_z(all, g, p))
	return r;
}
