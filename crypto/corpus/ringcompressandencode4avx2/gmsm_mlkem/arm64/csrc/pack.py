#!/usr/bin/env python3
"""Writes the ML-KEM kernels that compress and pack, or unpack and decompress.

usage: pack.py function d interval

function is enc or dec, d the number of bits per coefficient, interval the wanted
number of cycles per block of the software-pipelined loop.

enc: every coefficient x in [0,3329) becomes c = round(2^d x/3329) mod 2^d. The multiplications
give c in [0,2^d]; 2^d stands for 0, and the packing steps drop its top bit.
dec: every d-bit field y becomes round(3329 y/2^d).
"""
import sys
from sched import Block, encode, pipeline

KIND, D, II = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
Q = 3329
b = Block()
setup, consts, tables = [], 0, []


def const(value, kind):
    """a register with the value in every lane"""
    global consts
    r, consts = 31 - consts, consts + 1
    setup.extend(["\tMOVD $%d, R9" % value, "dup v%d.%s, %s9" % (r, kind, "x" if kind == "2d" else "w")])
    return "#%d" % r


def table(width, *lanes):
    """a register with the given lanes of width bytes, repeated to 16 bytes"""
    global consts
    r, consts = 31 - consts, consts + 1
    data = b"".join((x % 256**width).to_bytes(width, "little") for x in lanes)
    data *= 16 // len(data)
    tables.append(data)
    setup.append("ldr q%d, [x10, #%d]" % (r, 16 * len(tables) - 16))
    return "#%d" % r


def each(name, kind, *lists, imm=None):
    n = max(len(l) for l in lists if isinstance(l, list))
    return [b.vec(name, kind, *(l[i] if isinstance(l, list) else l for l in lists), imm=imm) for i in range(n)]


def halve(name, kind, v):
    """pairwise: the even (uzp1) or odd (uzp2) elements, or pairwise sums (addp)"""
    return [b.vec(name, kind, v[i], v[i + 1]) for i in range(0, len(v), 2)]


def load(ptr, n):
    return sum((b.load(ptr, 16 * i, 16 * n) for i in range(0, n, 2)), [])


def store(v):
    for i in range(0, len(v), 2):
        b.store(v[i], v[i + 1], "x1", 16 * i, 16 * len(v))


def store2(pairs):
    """interleaves the elements of each pair. ST2 has no offset, so every one has its own pointer"""
    del pointers["x1"]
    setup.append("\tMOVD $%d, R7" % (32 * len(pairs)))
    for i, v in enumerate(pairs):
        b.groups.append(v)
        b.add("st2 { v{%s}.8h, v{%s}.8h }, [x%d], x7" % (v + (i + 1,)))
        if i:
            setup.append("\tADD $%d, R1, R%d" % (32 * i, i + 1))


def compress16(n):
    """16 values per vector as bytes. SQDMULH by 20159 = ceil(2^26/3329) gives floor(2^11 x/3329)
    closely enough that a rounding shift gives the right result for every x."""
    x = each("sqdmulh", "8h", load("x1", n), const(20159, "8h"))
    out = []
    for i in range(0, n, 2):
        d = b.new()
        b.add("rshrn v{%s}.8b, v{%s}.8h, #%d" % (d, x[i], 11 - D))
        b.add("rshrn2 v{%s}.16b, v{%s}.8h, #%d" % (d, x[i + 1], 11 - D))
        out.append(d)
    return out


def compress32(n):
    """pairs of values in 32-bit lanes. SQRDMULH by round(2^(31+d)/3329) is the exactly
    rounded product for a coefficient in a 32-bit lane. SLI joins the even and the odd ones."""
    x = load("x1", n)
    k = const((2**(32 + D) // Q + 1) // 2, "4s")
    even = each("sqrdmulh", "4s", each("and", "16b", x, const(0xffff, "4s")), k)
    odd = each("sqrdmulh", "4s", each("ushr", "4s", x, imm=16), k)
    for e, o in zip(even, odd):
        b.update("sli", "4s", e, o, imm=D)
    return even


def store40(v):
    """v holds groups of 40 bits from bit 12 of 64-bit lanes; bit 52 may be dirty and ends
    up in a byte that the lookup leaves out. Four vectors become 40 bytes."""
    v = each("ushr", "2d", v, imm=12)
    low = table(1, *(list(range(5)) + list(range(8, 13)) + 6 * [255]))
    last = table(1, *([4] + list(range(8, 13)) + list(range(16, 21)) + list(range(24, 29))))
    for i in range(3):
        b.storeq(b.tbl(v[i], low), "x0", 10 * i, 40, i > 0)
    b.storeq(b.tbl2(v[2], v[3], last), "x0", 24, 40, True)


pointers = {}
if KIND == "enc":
    args = "out []byte, f *ringElement"
    if D == 1:  # 1 iff 833 <= x <= 2496, i.e. x - 833 < 1664 unsigned; AND with bit weights, then add
        blocks, pointers = 4, dict(x0=8, x1=128)
        x = each("add", "8h", load("x1", 8), const(65536 - 833, "8h"))
        limit = const(1664, "8h")
        x = [b.vec("cmhi", "8h", limit, v) for v in x]
        x = each("and", "16b", halve("uzp1", "16b", x), table(8, 0x8040201008040201))
        x, = halve("addp", "16b", halve("addp", "16b", x))
        b.add("str d{%s}, [x0, #]" % b.vec("addp", "16b", x, x), 0, 8)
    if D == 4:
        blocks, pointers = 4, dict(x0=32, x1=128)
        x = compress16(8)
        lo, hi = halve("uzp1", "16b", x), halve("uzp2", "16b", x)
        for l, h in zip(lo, hi):
            b.update("sli", "16b", l, h, imm=4)
        b.store(lo[0], lo[1], "x0", 0, 32)
    if D == 5:  # neighbours are joined at the boundary between them: 5 -> 10 -> 20 -> 40 bits
        blocks, pointers = 4, dict(x0=40, x1=128)
        x = each("ushl", "16b", compress16(8), table(1, 3, 0))
        x = each("ushl", "8h", x, table(2, 3, -3))
        store40(each("ushl", "4s", x, table(4, 6, -6)))
    if D == 10:
        blocks, pointers = 8, dict(x0=40, x1=64)
        store40(each("ushl", "4s", compress32(4), table(4, 12, 0)))
    if D == 11:  # l and h are the halves of the 88-bit groups, 44 bits from bit 10
        blocks, pointers = 8, dict(x0=44, x1=64)
        x = each("ushl", "4s", compress32(4), table(4, 10, 0))
        l, h = halve("uzp1", "2d", x), halve("uzp2", "2d", x)
        lo, hi = each("shl", "2d", h, imm=34), each("ushr", "2d", h, imm=30)
        for i in range(2):
            b.update("usra", "2d", lo[i], l[i], imm=10)
        x = [b.vec(z, "2d", lo[i], hi[i]) for i in range(2) for z in ("zip1", "zip2")]
        for i in range(3):
            b.storeq(x[i], "x0", 11 * i, 44, i > 0)
        last = table(1, *(list(range(6, 11)) + list(range(16, 27))))
        b.storeq(b.tbl2(x[2], x[3], last), "x0", 28, 44, True)
    name, frame = "ringCompressAndEncode%dNEON" % D, 32
    params = ["MOVD out_base+0(FP), R0", "MOVD f+24(FP), R1"]
else:
    q = const(Q, "8h")
    # The second index of a pair is for a vector that is loaded earlier than its group
    # begins, so that nothing behind the input is read.
    pairs = [0, 1, 1, 2, 2, 3, 3, 4, 5, 6, 6, 7, 7, 8, 8, 9]  # the 16-bit lanes with the 10 bits from bit 0, 10, 20 ...
    if D == 4:  # table lookup, low and high bytes
        blocks, pointers = 4, dict(x0=32, x1=128)
        consts, setup = 0, []
        x, mask = b.load("x0", 0, 32), const(0x0f0f, "8h")
        lo, hi = each("and", "16b", x, mask), each("ushr", "16b", x, imm=4)
        value = [(Q * y + 8) >> 4 for y in range(16)]
        tl, th = table(1, *value), table(1, *(v >> 8 for v in value))
        x = [b.vec(z, "16b", lo[i], hi[i]) for i in range(2) for z in ("zip1", "zip2")]
        x = [(b.tbl(tl, v), b.tbl(th, v)) for v in x]
        store([b.vec(z, "16b", *v) for v in x for z in ("zip1", "zip2")])
    if D == 5:  # pairs of fields at bits 5..14 of 16-bit lanes; SQRDMULH(y<<10, 3329) = round(3329 y/32)
        blocks, pointers = 4, dict(x0=40, x1=128)
        x = [b.loadq("x0", o, 40) for o in (0, 4, 20, 24)]
        at = [table(1, *pairs), table(1, *(i + 6 for i in pairs))]
        x = [b.tbl(v, at[i % 2]) for i, v in enumerate(x)]
        x = each("ushl", "8h", x, table(2, 5, 3, 1, -1))
        mask = const(0x7c00, "8h")
        even = each("sqrdmulh", "8h", each("and", "16b", each("shl", "8h", x, imm=5), mask), q)
        odd = each("sqrdmulh", "8h", each("and", "16b", x, mask), q)
        store2(list(zip(even, odd)))
    if D == 10:  # y at bits 5..14 of 16-bit lanes; SQRDMULH(y<<5, 3329) = round(3329 y/1024)
        blocks, pointers = 8, dict(x0=40, x1=64)
        x = [b.loadq("x0", o, 40) for o in (0, 4, 20, 24)]
        at = [table(1, *pairs), table(1, *(i + 6 for i in pairs))]
        x = [b.tbl(v, at[i % 2]) for i, v in enumerate(x)]
        x = each("ushl", "8h", x, table(2, 5, 3, 1, -1))
        store(each("sqrdmulh", "8h", each("and", "16b", x, const(0x7fe0, "8h")), q))
    if D == 11:
        # A field can touch three bytes. After a shift of the halves of a group, up by 2 for
        # fields 0..3 and down by 2 for fields 4..7 in the word from byte 3, every field lies
        # within two bytes. SQRDMULH(y<<4, 3329) = round(3329 y/2048).
        blocks, pointers = 8, dict(x0=44, x1=64)
        x = [b.loadq("x0", o, 44) for o in (0, 6, 22, 28)]
        halves = list(range(8)) + list(range(3, 11))
        at = [table(1, *halves), table(1, *(i + 5 for i in halves))]
        x = [b.tbl(v, at[i % 2]) for i, v in enumerate(x)]
        x = each("ushl", "2d", x, table(8, 2, -2))
        x = [b.tbl(v, t) for t in [table(1, 0, 1, 1, 2, 3, 4, 4, 5, 10, 11, 11, 12, 13, 14, 14, 15)] for v in x]
        x = each("ushl", "8h", x, table(2, 2, -1, 4, 1))
        store(each("sqrdmulh", "8h", each("and", "16b", x, const(0x7ff0, "8h")), q))
    if D < 10:
        name, args, frame = "ringDecodeAndDecompress%dNEON" % D, "b *[%d]byte, f *ringElement" % (32 * D), 16
        params = ["MOVD b+0(FP), R0", "MOVD f+8(FP), R1"]
    else:
        name, args, frame = "decodeAndDecompressU%dNEON" % D, "dst []ringElement, c []byte", 48
        params = ["MOVD dst_base+0(FP), R1", "MOVD dst_len+8(FP), R8", "MOVD c_base+24(FP), R0",
                  "CMP $0, R8", "BLE done", "LSL $3, R8, R8"]
        blocks = ">8"

loop = pipeline(b, blocks, pointers, range(32 - consts), II)
print("""// Code generated by csrc/pack.py; DO NOT EDIT.

#include "textflag.h"
""")
if tables:
    data = b"".join(tables)
    for i in range(0, len(data), 8):
        print("DATA %s_table<>+%d(SB)/8, $0x%016x" % (name, i, int.from_bytes(data[i:i + 8], "little")))
    print("GLOBL %s_table<>(SB), RODATA|NOPTR, $%d\n" % (name, len(data)))
    setup.insert(0, "\tMOVD $%s_table<>(SB), R10" % name)
print("// func %s(%s)\nTEXT ·%s(SB), NOSPLIT, $0-%d" % (name, args, name, frame))
print("\t" + "\n\t".join(params))
print("\n".join(encode(setup + loop)))
if name.startswith("decode"):
    print("\ndone:\n\tRET")
