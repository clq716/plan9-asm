#!/usr/bin/env python3
"""gen.py BITS writes aesInt<BITS>BatchGenHashStates_arm64.s for keys of 192, 256 or 320 bits.

The rows are independent, so the loop is software-pipelined: one pass finishes four rows and starts others.
What Kunpeng 920B needs (measured):
- It has two AES units and assigns vector instructions to its four pipes by their position. Two AESE+AESMC pairs
  followed by two or three other vector instructions run in parallel; an alternating sequence takes 50% longer.
  A pass is therefore a sequence of such groups. SCHEDULE holds the group of every operation of two rows.
- FMOV and UMOV to general registers occupy the AES units, so both halves of the first hash are combined with
  EXT and EOR. The result is stored in 16 bytes, the store of the other hash overwrites the surplus.
- About six instructions start per cycle: loads and stores in pairs, pointers advance with post-indexed addresses.
"""
import sys

BITS = int(sys.argv[1])
ROW = BITS // 8
NAME = f"aesInt{BITS}BatchGenHashStates"
UNROLL = 2  # units of two rows per pass, because the values live longer than one unit

# CryptedPi of the original: V[i]. C[i] = AESMC(AESE(V[i], 0)), the first step of every hash with that constant.
V = [(0x822233b93c11087c, 0xd2b32f4adde873da), (0xae9c2fc7dd17bcdb, 0x859110441a1569fc), (0x47087d794fffb5c9, 0xb7b6c8f565414445), (0xfd260edabb308f8d, 0x3ddefc67bc565a13),
     (0xe4c1d50223544f10, 0xaf40e05725c3192b), (0x281d8ab9a16382e9, 0xddc10c903b63a6cf), (0x852d3ad603e8df72, 0xa6642b57d1011deb), (0x5063d25a1cb7b6b9, 0xb2623e6241e8e46e)]


def aes_round(v):
    def mul(a, b):
        r = 0
        while b:
            r ^= a * (b & 1)
            a = a << 1 ^ (a >> 7) * 0x11b
            b >>= 1
        return r

    def sbox(a):
        q = next((b for b in range(1, 256) if mul(a, b) == 1), 0)
        return 0x63 ^ q ^ (q * 0x1010101 >> 7 ^ q * 0x1010101 >> 6 ^ q * 0x1010101 >> 5 ^ q * 0x1010101 >> 4) & 255

    s = [sbox(b) for b in v[0].to_bytes(8, "little") + v[1].to_bytes(8, "little")]
    s = [s[(i + 4 * (i % 4)) % 16] for i in range(16)]
    o = bytes(mul(s[i], 2) ^ mul(s[i // 4 * 4 + (i + 1) % 4], 3) ^ s[i // 4 * 4 + (i + 2) % 4] ^ s[i // 4 * 4 + (i + 3) % 4] for i in range(16))
    return int.from_bytes(o[:8], "little"), int.from_bytes(o[8:], "little")


def xor(a, b):
    return a[0] ^ b[0], a[1] ^ b[1]


C = [aes_round(v) for v in V]
VALUE = {f"C{i}": c for i, c in enumerate(C)}
VALUE.update(V2=V[2], V7=V[7], K3=xor(C[3], V[2]), K6=xor(C[6], V[7]))
CONST = ["C0", "C1", "K3", "C4", "C5", "K6"] if BITS < 320 else ["C0", "C1", "V2", "C3", "C4", "C5", "C6", "V7"]
FREE = list(range(len(CONST), 32))

SCHEDULE = {
    192: [2, 0, 3, 3, 6, 7, 8, 10, 13, 10, 11, 13, 15, 17, 1, 1, 2, 4, 5, 6, 8, 11, 8, 9, 12, 13, 17, 18, 22, 21, 23, 23, 17],
    256: [0, 1, 2, 3, 6, 4, 8, 10, 5, 6, 10, 11, 15, 0, 1, 2, 4, 8, 5, 9, 13, 6, 7, 12, 13, 15, 16, 20, 17, 21, 21, 15],
    320: [17, 17, 12, 15, 19, 18, 20, 21, 21, 22, 25, 26, 27, 29, 25, 23, 27, 26, 28, 6, 10, 12, 9, 15, 14, 16, 20, 21, 24, 26, 27, 28, 13, 14, 16, 16, 17, 30, 31, 31, 33, 35, 19],
}


class Op:
    def __init__(self, kind, out, ins, offset=0, dead=None, after=()):
        self.kind, self.out, self.ins, self.offset, self.dead, self.after = kind, out, ins, offset, dead, after


def rows(n):
    """The operations for n rows (1 or 2). pair is AESE d, k and AESMC d: it overwrites d."""
    ops, h, b = [], [], []

    def load(offset, *names):
        ops.append(Op("load", names, [], offset))

    def eor(name, x, y):
        ops.append(Op("eor", (name,), [x, y]))
        return name

    def pair(name, d, k):
        ops.append(Op("pair", (name,), [d, k], dead=d))
        return name

    def store(offset, *names, after=()):
        ops.append(Op("store", (), list(names), offset, after=after))
        return ops[-1]

    for r in range(n):
        x, y, z, v = f"X{r}", f"Y{r}", f"Z{r}", f"V{r}"
        if BITS == 256:
            load(32 * r, x, y)
        elif n == 1:
            load(0, x)
            load(ROW - 16, y)
            if BITS == 320:
                load(0, v)
                load(16, z)
        elif BITS == 192:
            if r == 0:
                load(0, x)
                load(8, y, "X1")
            else:
                load(32, y)
        elif r == 0:
            load(0, x, z)
            load(0, v)
            load(24, y, "X1")
        else:
            load(40, v, z)
            load(64, y)
        if BITS < 320:
            t, u = eor(f"T{r}", x, "C0"), eor(f"U{r}", y, "C5")
            y1, x1 = pair(f"y1{r}", y, "C1"), pair(f"x1{r}", x, "C4")
            y2, x2 = pair(f"y2{r}", t, y1), pair(f"x2{r}", u, x1)
            b.append(eor(f"B{r}", x2, "K6"))
            p = eor(f"P{r}", y2, "K3")
            y3 = pair(f"y3{r}", y2, "K3")
            q = eor(f"Q{r}", y3, p)
            h.append(eor(f"H{r}", pair(f"y4{r}", p, y3), q))
        else:
            s, u = eor(f"S{r}", y, "C3"), eor(f"U{r}", z, "C5")
            a1, e = pair(f"a1{r}", x, "C0"), pair(f"e1{r}", z, "C1")
            e = eor(f"E{r}", e, "V2")
            a2 = pair(f"a2{r}", s, a1)
            t = eor(f"T{r}", a2, e)
            a3 = pair(f"a3{r}", e, a2)
            q = eor(f"Q{r}", a3, t)
            h.append(eor(f"H{r}", pair(f"a4{r}", t, a3), q))
            v1, d = pair(f"v1{r}", v, "C4"), pair(f"d1{r}", y, "C6")
            d = eor(f"D{r}", d, "V7")
            b.append(eor(f"B{r}", pair(f"v2{r}", u, v1), d))
    ops.append(Op("ext", ("E",), [h[0], h[-1]]))  # high half of the first row, low half of the last one
    w = [eor(f"W{r}", h[r], "E") for r in range(n)]
    first = store(0, *w)  # 0: hash of row 0, 24: hash of row 1; the rest is overwritten below
    store(8, b[0], after=(first,))
    if n == 2:
        store(32, b[1])
    return ops


def predecessors(ops):
    producer = {x: i for i, o in enumerate(ops) for x in o.out}
    pred = [set() for _ in ops]
    for i, o in enumerate(ops):
        pred[i] |= {producer[x] for x in o.ins if x in producer} | {ops.index(a) for a in o.after}
        if o.dead:
            pred[i] |= {j for j, p in enumerate(ops) if j != i and o.dead in p.ins}
    return pred


def order(ops, group, groups):
    """(operation, stage) in program order: loads, two pairs, other vector instructions, stores"""
    pred, depth = predecessors(ops), {}

    def deep(i):
        if i not in depth:
            depth[i] = 1 + max([deep(p) for p in pred[i] if group[p] == group[i]], default=0)
        return depth[i]

    rank = dict(load=0, pair=1, eor=2, ext=2, store=3)
    seq = sorted(range(len(ops)), key=lambda i: (group[i] % groups, rank[ops[i].kind], deep(i), i))
    return [(ops[i], group[i] // groups) for i in seq]


def allocate(seq):
    """registers for values whose lifetimes wrap around the loop"""
    length = len(seq)
    at = {id(o): k + stage * length for k, (o, stage) in enumerate(seq)}
    value, span = {}, {}
    for o, _ in sorted(seq, key=lambda x: at[id(x[0])]):
        for x in o.out:
            value[x] = value[o.dead] if o.dead else x
        for x in o.out + tuple(x for x in o.ins if x not in CONST):
            first, last = span.get(value[x], (at[id(o)], 0))
            span[value[x]] = first, max(last, at[id(o)])
    busy, reg = {r: set() for r in FREE}, {}
    for x, (first, last) in sorted(span.items(), key=lambda s: s[1][0] - s[1][1]):
        slots = {k % length for k in range(first, last)}
        assert last - first <= length
        reg[x] = next(r for r in FREE if not busy[r] & slots)
        busy[reg[x]] |= slots
    return {**{x: reg[v] for x, v in value.items()}, **{c: i for i, c in enumerate(CONST)}}


class Pointer:
    """Base register that points to `base` bytes after the start of the rows of the current pass."""

    def __init__(self, reg, base=0):
        self.reg, self.base = reg, base

    def text(self, offset, post=0):
        d = offset - self.base
        if post:
            assert d == 0
            self.base += post
            return f"({self.reg})"
        return f"{d or ''}({self.reg})"

    def reaches(self, offset, two):
        d = offset - self.base
        return d % 16 == 0 and -1024 <= d <= 1008 if two else d % 16 == 0 and d >= 0 or -256 <= d <= 255


def instruction(o, reg, stage, pointers, post):
    """post: {operation: stride} for the instructions that advance their pointer"""
    r = [reg[x] for x in o.ins]
    if o.kind == "eor":
        return [f"VEOR\tV{r[1]}.B16, V{r[0]}.B16, V{reg[o.out[0]]}.B16"]
    if o.kind == "ext":
        return [f"VEXT\t$8, V{r[1]}.B16, V{r[0]}.B16, V{reg[o.out[0]]}.B16"]
    if o.kind == "pair":
        d = reg[o.out[0]]
        return [f"AESE\tV{r[1]}.B16, V{d}.B16", f"AESMC\tV{d}.B16, V{d}.B16"]
    stride = PASS * (ROW if o.kind == "load" else 24)
    f = [f"F{reg[x]}" for x in (o.out if o.kind == "load" else o.ins)]
    offset, p = o.offset - stage * stride, "R1"
    if o.kind == "load":
        p = "R0" if id(o) not in SECOND else "R3"
    p = pointers[p]
    if len(f) == 2 and not p.reaches(offset, True):  # outside the loop: two single instructions
        assert o.kind == "load" and p.reaches(offset, False) and p.reaches(offset + 16, False)
        return [f"FMOVQ\t{p.text(offset + 16 * i)}, {f[i]}" for i in (0, 1)]
    assert p.reaches(offset, len(f) == 2), (o.kind, offset, p.base)
    advance = post.get(id(o), 0)
    address = p.text(offset, advance)
    suffix = ".P" if advance else ""
    address = f"{advance}{address}" if advance else address
    data = f"({f[0]}, {f[1]})" if len(f) == 2 else f[0]
    op = ("FLDPQ" if o.kind == "load" else "FSTPQ") if len(f) == 2 else "FMOVQ"
    return [f"{op}{suffix}\t{address}, {data}" if o.kind == "load" else f"{op}{suffix}\t{data}, {address}"]


out = []


def emit(*lines):
    out.extend("\t" + x for x in lines)


def label(name):
    out.append(name + ":")


def simple(n):
    """n rows in the order of their dependencies; out-of-order execution overlaps the calls"""
    global PASS
    ops, keep = rows(n), PASS
    pred, lat = predecessors(ops), dict(load=5, pair=2, eor=2, ext=2, store=0)
    height = {}
    for i in reversed(range(len(ops))):
        height[i] = lat[ops[i].kind] + max([height[j] for j in range(len(ops)) if i in pred[j]], default=0)
    done, seq = set(), []
    while len(done) < len(ops):
        i = max((i for i in range(len(ops)) if i not in done and pred[i] <= done), key=lambda i: (height[i], -i))
        done.add(i)
        seq.append((ops[i], 0))
    PASS = n
    pointers = dict(R0=Pointer("R0"), R1=Pointer("R1"), R3=Pointer("R0"))
    reg = allocate(seq)
    for o, _ in seq:
        emit(*instruction(o, reg, 0, pointers, {}))
    PASS = keep


# ---------------------------------------------------------------- the loop
unit, group = rows(2), list(SCHEDULE[BITS])
UNIT_GROUPS = sum(o.kind == "pair" for o in unit) // 2
ops, groups = [], []
for k in range(UNROLL):
    copy = {}
    for o, g in zip(unit, group):
        name = lambda x: x if x in CONST else f"{x}.{k}"
        copy[id(o)] = Op(o.kind, tuple(map(name, o.out)), [name(x) for x in o.ins], o.offset + 2 * k * (ROW if o.kind == "load" else 24), o.dead and name(o.dead))
        copy[id(o)].after = tuple(copy[id(a)] for a in o.after) if all(id(a) in copy for a in o.after) else ()
        ops.append(copy[id(o)])
        groups.append(g + k * UNIT_GROUPS)
PASS = 2 * UNROLL
IN, OUT = PASS * ROW, PASS * 24
seq = order(ops, groups, UNROLL * UNIT_GROUPS)
STAGES = 1 + max(s for _, s in seq)
reg = allocate(seq)
# LDP needs multiples of 16: rows of 320 bits use a second pointer for the other half of the pairs
SECOND = {id(o) for o in ops if BITS == 320 and o.kind == "load" and len(o.out) == 2 and o.offset % 16}


def carrier(which, stride):
    """the instruction that advances the pointer: one that leaves all others of this pointer in reach"""
    mem = [(o, o.offset - s * stride) for o, s in seq if which(o)]
    for c, base in mem:
        p, ok = Pointer("", base), True
        for o, offset in mem:
            ok &= p.reaches(offset, len(o.out or o.ins) == 2)
            if o is c:
                p.base += stride
        if ok:
            return c, base
    raise SystemExit("no post-indexed form")


carriers = dict(R0=carrier(lambda o: o.kind == "load" and id(o) not in SECOND, IN), R1=carrier(lambda o: o.kind == "store", OUT))
if SECOND:
    carriers["R3"] = carrier(lambda o: id(o) in SECOND, IN)
step = dict(R0=IN, R1=OUT, R3=IN)


def add(n, a, b=None):
    if n or b and a != b:
        emit((f"ADD\t${n}, " if n > 0 else f"SUB\t${-n}, ") + (a if b in (None, a) else f"{a}, {b}"))


def passes(stages, pointers):
    for o, s in seq:
        if s in stages:
            emit(*instruction(o, reg, s, pointers, {}))


out.append(f"""// Code generated by csrc/gen.py; DO NOT EDIT.
// Copyright 2021 Matrix Origin
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

#include "textflag.h"

// CryptedPi after the steps that do not depend on the data: {", ".join(CONST)}""")
for i, c in enumerate(CONST):
    out.append(f"DATA hashKeys<>+{16 * i:#04x}(SB)/8, $0x{VALUE[c][0]:016x}")
    out.append(f"DATA hashKeys<>+{16 * i + 8:#04x}(SB)/8, $0x{VALUE[c][1]:016x}")
out.append(f"GLOBL hashKeys<>(SB), NOPTR|RODATA, ${16 * len(CONST)}\n")
out.append(f"// func {NAME}(data *[{BITS // 64}]uint64, states *[3]uint64, length int)")
out.append(f"TEXT ·{NAME}(SB), NOSPLIT, $0-24")
emit("MOVD\tdata+0(FP), R0", "MOVD\tstates+8(FP), R1", "MOVD\tlength+16(FP), R2", "MOVD\t$hashKeys<>(SB), R3")
emit("VLD1.P\t64(R3), [V0.B16, V1.B16, V2.B16, V3.B16]", f"VLD1\t(R3), [{', '.join(f'V{i}.B16' for i in range(4, len(CONST)))}]")
emit(f"SUBS\t${PASS * STAGES}, R2", "BLT\tshort")
out.append(f"\n\t// start the first {PASS * (STAGES - 1)} rows")
if SECOND:
    emit("ADD\t$8, R0, R3")
for p in range(STAGES - 1):
    # pointers: start of the rows that begin in this pass
    pointers = dict(R0=Pointer("R0"), R1=Pointer("R1"), R3=Pointer("R3", 8))
    passes(range(p + 1), pointers)
    for r in ("R0", "R1", "R3")[: 3 if SECOND else 2]:
        last = p == STAGES - 2
        add(step[r] + (carriers[r][1] - pointers[r].base if last else 0), r)
out.append("\n\t// " + f"{PASS} rows per pass")
label("loop")
pointers = {r: Pointer(r, carriers[r][1]) for r in carriers}
post = {id(c): step[r] for r, (c, _) in carriers.items()}
for k, (o, s) in enumerate(seq):
    if k == len(seq) - 3:
        emit(f"SUBS\t${PASS}, R2")
    emit(*instruction(o, reg, s, pointers, post))
emit("BGE\tloop")
out.append("\n\t// finish the rows that have begun")
for p in range(1, STAGES):
    pointers = {r: Pointer(r, carriers[r][1] - (p - 1) * step[r]) for r in carriers}
    passes(range(p, STAGES), pointers)
for r in ("R0", "R1"):
    add(-carriers[r][1], r)
emit(f"ADDS\t${PASS}, R2", "BNE\ttail", "RET\n")
label("short")
emit(f"ADD\t${PASS * STAGES}, R2")
label("tail")
emit("SUBS\t$2, R2", "BLT\tone\n")
label("two")
simple(2)
emit(f"ADD\t${2 * ROW}, R0", "ADD\t$48, R1", "SUBS\t$2, R2", "BGE\ttwo\n")
label("one")
emit("TBZ\t$0, R2, done")
simple(1)
label("done")
emit("RET")
print("\n".join(out))
