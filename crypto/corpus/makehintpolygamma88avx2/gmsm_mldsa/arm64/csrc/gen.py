#!/usr/bin/env python3
"""Writes the ML-DSA kernels that work on the buckets of Decompose.

usage: gen.py function gamma vectors interval

vectors is the number of vectors of four coefficients per block, interval the wanted
number of cycles per block. gamma is 32 or 88, HALF = gamma2 = (q-1)/gamma. SCALE is floor(2^47 / HALF), a little
below the exact quotient. For |x| <= q the high half h of sqdmulh(x, SCALE) is the
number of the half bucket:
    x > 0:  h = ceil(x/HALF) - 1     x = 0:  h = 0     x < 0:  h = -ceil(-x/HALF)
With the low half kept, a rounding shift by 17 gives x/(2*HALF) rounded to the
nearest integer, halves towards zero, which is what Decompose needs.
"""
import sys
from sched import Block, encode, pipeline

Q = 8380417
FUNC, GAMMA, N, II = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])
HALF = (Q - 1) // GAMMA
BUCKETS = GAMMA // 2
SCALE = 2**47 // HALF

b = Block()
setup, consts, tables = [], 0, []


def const(value, kind):
    """a register with the value in every lane"""
    global consts
    r, consts = 31 - consts, consts + 1
    if kind == "16b":
        setup.append("movi v%d.16b, #%d" % (r, value % 256))
    else:
        setup.extend(["\tMOVD $%d, R9" % (value % 2**32), "dup v%d.4s, w9" % r])
    return "#%d" % r


def table(name, *rows):
    """registers with the given bytes"""
    global consts
    regs = [31 - consts - i for i in range(len(rows))]
    consts += len(rows)
    data = b"".join(bytes(r) for r in rows)
    for i in range(0, len(data), 8):
        tables.append("DATA %s<>+%d(SB)/8, $0x%016x" % (name, i, int.from_bytes(data[i:i + 8], "little")))
    tables.append("GLOBL %s<>(SB), RODATA|NOPTR, $%d" % (name, len(data)))
    setup.append("\tMOVD $%s<>(SB), R9" % name)
    setup.extend("ldr q%d, [x9, #%d]" % (r, 16 * i) for i, r in enumerate(regs))
    return ["#%d" % r for r in regs]


def load(ptr):
    return sum((b.load(ptr, 16 * i, 16 * N) for i in range(0, N, 2)), [])


def each(name, kind, *lists, imm=None):
    n = max(len(l) for l in lists if isinstance(l, list))
    return [b.vec(name, kind, *(l[i] if isinstance(l, list) else l for l in lists), imm=imm) for i in range(n)]


def halve(name, kind, v):
    """pairwise: the even (uzp1) or odd (uzp2) elements"""
    return [b.vec(name, kind, v[i], v[i + 1]) for i in range(0, len(v), 2)]


def high_bytes(v):
    """the high halves of the products as bytes, every value fits in seven bits and a sign"""
    return halve("uzp1", "16b", halve("uzp2", "8h", v))


def widen(v, ptr):
    """stores bytes as 32-bit integers"""
    index = table("widen", *(sum(([k + i, 255, 255, 255] for i in range(4)), []) for k in range(0, 16, 4)))
    r = [b.tbl(x, i) for x in v for i in index]
    for i in range(0, N, 2):
        b.store(r[i], r[i + 1], ptr, 16 * i, 16 * N)


if FUNC == "decomposeSubToR0":
    # d = w - cs2 stands for t = d or t = d + q. The bucket k of d is computed without
    # reducing first: for negative d it is the bucket of t minus BUCKETS. The centred
    # remainder is then d - k*2*HALF, plus 1 for negative k and minus 1 for
    # k = BUCKETS, because q = BUCKETS*2*HALF + 1.
    args, pointers = "w, cs2 *fieldElement, out *int32", dict(x0=16 * N, x1=16 * N, x2=16 * N)
    scale = const(SCALE, "4s")
    d = each("sub", "4s", load("x0"), load("x1"))
    k = each("srshr", "4s", each("sqdmulh", "4s", d, scale), imm=17)
    if GAMMA == 32:  # floor(k*q/16) contains both corrections
        d = each("sub", "4s", d, each("sshr", "4s", each("mul", "4s", k, const(Q, "4s")), imm=4))
    else:
        width, last = const(2 * HALF, "4s"), const(BUCKETS, "4s")
        for i in range(N):
            b.update("mls", "4s", d[i], k[i], width)
            b.update("usra", "4s", d[i], k[i], imm=31)
        d = each("add", "4s", d, each("cmeq", "4s", k, last))
    for i in range(0, N, 2):
        b.store(d[i], d[i + 1], "x2", 16 * i, 16 * N)

if FUNC == "useHintPoly":
    # n = -ceil(r/HALF), so ~n = 2*floor + u is the number of the half bucket below r and
    # u says that r is in its upper half. Without a hint the result is floor + u, with a
    # hint (one step towards r) it is floor + !u. So the hint only flips the lowest
    # bit, and the result is (~(n^h) + 1) >> 1 = -(n^h) >> 1.
    args, pointers = "h, r, out *fieldElement", dict(x0=16 * N, x1=16 * N, x2=16 * N)
    n = high_bytes(each("sqdmulh", "4s", load("x1"), const(-SCALE, "4s")))
    h = halve("uzp1", "16b", halve("uzp1", "8h", load("x0")))
    n = each("eor", "16b", n, h)
    o = each("shsub", "16b", const(0, "16b"), n)  # -1 .. BUCKETS
    if GAMMA == 32:
        o = each("and", "16b", o, const(BUCKETS - 1, "16b"))
    else:  # o - 44 as unsigned byte: 0 for 44, 211 for -1, otherwise above o
        p = each("shsub", "16b", const(-2 * BUCKETS, "16b"), n)
        o = each("umin", "16b", each("umin", "16b", o, p), const(BUCKETS - 1, "16b"))
    widen(o, "x2")

if FUNC == "makeHintPoly":
    # z = w - cs2 is reduced to [-q, 0), so that r = z + ct0 lies in [-q, q) without
    # another reduction. bucket(r) - bucket(z) is computed as bucket(r) + bucket(-z). It
    # is between 0 and BUCKETS, and both of these mean "same bucket".
    args, pointers = "ct0, cs2, w, hint *fieldElement", dict(x0=16 * N, x1=16 * N, x2=16 * N, x3=16 * N)
    z = each("sub", "4s", load("x2"), load("x1"))
    z = each("umax", "4s", z, each("add", "4s", z, const(-Q, "4s")))
    r = high_bytes(each("sqdmulh", "4s", each("add", "4s", z, load("x0")), const(SCALE, "4s")))
    z = high_bytes(each("sqdmulh", "4s", z, const(-SCALE, "4s")))
    d = each("srshr", "16b", r, imm=1)
    for x, y in zip(d, z):
        b.update("srsra", "16b", x, y, imm=1)
    if GAMMA == 32:
        differ, = table("differ", [0] + 15 * [1])  # TBL returns 0 for 16
        d = [b.tbl(differ, x) for x in d]
    else:  # 1 <= d <= 43
        d = each("add", "16b", d, const(-1, "16b"))
        d = each("cmhi", "16b", const(BUCKETS - 1, "16b"), d)
        d = each("and", "16b", d, const(1, "16b"))
    widen(d, "x3")

if FUNC.startswith("simpleBitPack"):
    x = each("urshr", "16b", high_bytes(each("sqdmulh", "4s", load("x1"), const(SCALE, "4s"))), imm=1)
    args = "dst *byte, f *fieldElement"
    if GAMMA == 32:  # two values per byte; bucket 16 becomes 0 because SLI drops bit 4 of both
        pointers = dict(x0=2 * N, x1=16 * N)
        lo, hi = halve("uzp1", "16b", x), halve("uzp2", "16b", x)
        for i in range(len(lo)):
            b.update("sli", "16b", lo[i], hi[i], imm=4)
        if N == 8:
            b.add("str q{%s}, [x0, #]" % lo[0], 0, 16)
        else:
            b.store(lo[0], lo[1], "x0", 0, 32)
    else:  # four values in three bytes, lowest bits first; bucket 44 becomes 0
        pointers = dict(x1=16 * N)
        x = each("umin", "16b", x, each("sub", "16b", x, const(BUCKETS, "16b")))
        even, odd = halve("uzp1", "16b", x), halve("uzp2", "16b", x)
        (v0,), (v2,), (v1,), (v3,) = (halve(u, "16b", l) for l in (even, odd) for u in ("uzp1", "uzp2"))
        r1, r2 = b.vec("ushr", "16b", v1, imm=2), b.vec("ushr", "16b", v2, imm=4)
        b.update("sli", "16b", v0, v1, imm=6)
        b.update("sli", "16b", r1, v2, imm=4)
        b.update("sli", "16b", r2, v3, imm=2)
        b.groups.append((v0, r1, r2))
        b.add("st3 { v{%s}.16b, v{%s}.16b, v{%s}.16b }, [x0], #48" % (v0, r1, r2))

FUNC += "Gamma%dNEON" % GAMMA
loop = pipeline(b, 64 // N, pointers, range(32 - consts), II)
params = [a.split()[0] for a in args.split(",")]
print("""// Code generated by csrc/gen.py; DO NOT EDIT.

#include "textflag.h"
""")
if tables:
    print("\n".join(tables) + "\n")
print("// func %s(%s)\nTEXT ·%s(SB), NOSPLIT, $0-%d" % (FUNC, args, FUNC, 8 * len(params)))
for i, p in enumerate(params):
    print("\tMOVD %s+%d(FP), R%d" % (p, 8 * i, i))
print("\n".join(encode(setup + loop)))
