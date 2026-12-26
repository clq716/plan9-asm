#!/usr/bin/env python3
"""gen.py writes aesBytesBatchGenHashStates_arm64.s.

The keys are independent, so the loops are software-pipelined: one pass finishes four keys and starts the next four.
There are two loops: keys of at most 16 bytes (callers pad short keys to 16) and keys of at most 64 bytes. A group of
four keys with a longer one is hashed key by key.
What Kunpeng 920B needs (measured):
- It has two AES units and assigns vector instructions to its four pipes by their position. Two AESE+AESMC pairs
  followed by two or three other vector instructions run in parallel; an alternating sequence takes 50% longer.
  A pass is therefore a sequence of such groups. SCHEDULE holds the group of every operation of two keys.
- FMOV and UMOV to general registers occupy the AES units, so both halves of the first hash are combined with
  EXT and EOR. The result is stored in 16 bytes, the store of the other hash overwrites the surplus.
- Keys of 17 to 64 bytes have one to three blocks in front of the last 16 bytes. The number varies from key to key, so
  there is no branch: the address of a missing block is replaced by the address of a constant that has the same effect
  as leaving out the step.
"""

NAME = "aesBytesBatchGenHashStates"
STRIDE = 96  # four slice headers and four states of 24 bytes per pass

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
VALUE.update({f"N{i}": xor(C[i], V[i]) for i in (0, 1, 2, 4, 5, 6)})  # C[i] ^ N[i] = V[i]: no block
VALUE.update(V2=V[2], K1=xor(C[0], V[1]), K47=xor(C[4], C[7]), K56=xor(C[5], V[6]))
TABLE = [f"C{i}" for i in range(8)] + ["N0", "N1", "N2", "N4", "N5", "N6", "C3", "V2", "K1", "K47", "K56"]
CONST = {16: ["C3", "V2", "K1", "K47", "K56"], 64: [f"C{i}" for i in range(8)]}  # V0, V1, ...
SCALAR = [r for r in range(5, 22) if r != 18]  # R3: N0, R4: N4, R22: keys to hash one by one, R23: 64

SCHEDULE = {
    16: [0, 1, 2, 3, 5, 3, 4, 5, 6, 7, 12, 7, 8, 9, 11, 12, 0, 1, 2, 3, 8, 3, 4, 5, 6, 7, 11, 7, 8, 10, 11, 12, 13, 14, 15, 14, 16, 17, 17, 13],
    64: [0, 1, 21, 7, 3, 5, 4, 7, 7, 6, 8, 6, 8, 8, 8, 9, 6, 7, 7, 9, 10, 11, 9, 10, 13, 10, 15, 16, 12, 13, 15, 16, 18, 0, 1, 18, 1, 2, 4, 2, 2, 2, 3, 7, 6, 4, 5, 5, 8, 3, 6, 7, 8, 9, 10, 3, 6, 11, 12, 13, 14, 11, 12, 13, 14, 17, 19, 20, 23, 20, 22, 24, 24, 24],
}


class Op:
    def __init__(self, kind, out, ins, offset=0, dead=None, after=()):
        self.kind, self.out, self.ins, self.offset, self.dead, self.after = kind, out, ins, offset, dead, after


def keys(limit, n):
    """The operations for n keys (1 or 2). Names of general registers start with r. pair is AESE d, k and AESMC d: it overwrites d."""
    ops, h, b = [], [], []

    def add(kind, out, ins, offset=0, **more):
        ops.append(Op(kind, out, ins, offset, **more))
        return out[0] if out else ops[-1]

    for i in range(n):
        eor = lambda name, x, y: add("eor", (name + str(i),), [x, y])
        pair = lambda name, d, k: add("pair", (name + str(i),), [d, k], dead=d)
        block = lambda name, base, offset: add("block", (name + str(i),), [base], offset)
        p, l, e = f"rp{i}", f"rl{i}", f"re{i}"
        add("header", (p, l), [], 24 * i)
        add("end", (e,), [p, l])
        length = lambda: add("length", (f"L{i}",), [], 24 * i + 8 * (1 - i))  # the low half of the first key, the high half of the second
        if limit == 16:
            x, y = block("x", e, -16), block("y", e, -16)
            length()
            a = pair("a1", pair("a0", x, "C3"), "V2")
            k = eor("k2", a, "K1")
            a = pair("a2", a, "K1")
            b.append(eor("B", pair("b0", y, "K47"), "K56"))
        else:
            length()
            for j in range(3):
                add("select", (f"rs{j}{i}", f"rt{j}{i}"), [p, l], 16 * j + 16)
            last = block("x3", e, -16)
            x, y = zip(*[(block(f"x{j}", f"rs{j}{i}", 16 * j), block(f"y{j}", f"rt{j}{i}", 16 * j)) for j in range(3)])
            s0 = pair("s0", x[0], "C0")
            k1 = eor("k1", s0, eor("s1", x[1], "C1"))
            s7 = eor("s7", last, "C7")
            a = pair("a0", last, "C3")
            a = pair("a1", eor("s2", x[2], "C2"), a)
            k = eor("k2", a, k1)
            a = pair("a2", k1, a)
            c = pair("b1", s7, pair("b0", y[0], "C4"))
            d = pair("s5", y[1], "C5")
            d = eor("d", d, eor("s6", y[2], "C6"))
            b.append(eor("B", c, d))
        k3 = eor("k3", a, k)
        a = pair("a3", k, a)
        k4 = eor("k4", a, k3)
        h.append(eor("H", pair("a4", k3, a), k4))
    add("ext", ("E",), [h[0], h[-1]])  # high half of the first key, low half of the last one
    w = [add("eor", (f"X{i}",), [add("eor", (f"W{i}",), [h[i], "E"]), f"L{i}"]) for i in range(n)]
    first = add("store", (), w)  # 0: hash of key 0, 24: hash of key 1; the rest is overwritten below
    add("store", (), [b[0]], 8, after=(first,))
    if n == 2:
        add("store", (), [b[1]], 32)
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
    """(operation, stage) in program order: loads and addresses, two pairs, other vector instructions, stores"""
    pred, depth = predecessors(ops), {}

    def deep(i):
        if i not in depth:
            depth[i] = 1 + max([deep(p) for p in pred[i] if group[p] == group[i]], default=0)
        return depth[i]

    rank = dict(pair=1, eor=2, ext=2, store=3)
    seq = sorted(range(len(ops)), key=lambda i: (group[i] % groups, rank.get(ops[i].kind, 0), deep(i), i))
    return [(ops[i], group[i] // groups) for i in seq]


def allocate(seq, const, keep=(), fixed={}):
    """registers for values whose lifetimes wrap around the loop; keep: values that are needed at the end of the pass"""
    length = len(seq)
    at = {id(o): k + stage * length for k, (o, stage) in enumerate(seq)}
    value, span = {}, {}
    for o, _ in sorted(seq, key=lambda x: at[id(x[0])]):
        for x in o.out:
            value[x] = value[o.dead] if o.dead else x
        for x in o.out + tuple(x for x in o.ins if x not in const):
            first, last = span.get(value[x], (at[id(o)], 0))
            use = at[id(o)] + (o.kind == "select" and x in o.ins)  # its first result must not overwrite an operand
            span[value[x]] = first, max(last, use, length if x in keep else 0)
    busy, reg = {}, {}
    for x, (first, last) in sorted(span.items(), key=lambda s: (s[0] not in fixed, s[1][0] - s[1][1], s[0])):
        slots = {k % length for k in range(first, last)}
        assert last - first <= length
        choice = [fixed[x]] if x in fixed else [f"R{i}" for i in SCALAR] if x[0] == "r" else [f"V{i}" for i in range(len(const), 32)]
        reg[x] = next(r for r in choice if not busy.get(r, set()) & slots)
        busy.setdefault(reg[x], set()).update(slots)
    return {**{x: reg[v] for x, v in value.items()}, **{c: f"V{i}" for i, c in enumerate(const)}}


class Pointer:
    """Base register that points to `base` bytes after the start of the headers or states of the group that begins in this pass."""

    def __init__(self, reg, base=0):
        self.reg, self.base = reg, base

    def reaches(self, offset):
        return -256 <= offset - self.base <= 255

    def text(self, offset, advance=0):
        d = offset - self.base
        self.base += advance
        assert d == 0 or not advance
        return f"{advance or d or ''}({self.reg})"


def instruction(o, reg, stage, pointers, post):
    """post: the instructions that advance their pointer"""
    r, d = [reg[x] for x in o.ins], [reg[x] for x in o.out]
    if o.kind == "eor":
        return [f"VEOR\t{r[1]}.B16, {r[0]}.B16, {d[0]}.B16"]
    if o.kind == "ext":
        return [f"VEXT\t$8, {r[1]}.B16, {r[0]}.B16, {d[0]}.B16"]
    if o.kind == "pair":
        return [f"AESE\t{r[1]}.B16, {d[0]}.B16", f"AESMC\t{d[0]}.B16, {d[0]}.B16"]
    if o.kind == "end":
        return [f"ADD\t{r[1]}, {r[0]}, {d[0]}"]
    if o.kind == "select":
        return [f"CMP\t${o.offset}, {r[1]}", f"CSEL\tHI, {r[0]}, R3, {d[0]}", f"CSEL\tHI, {r[0]}, R4, {d[1]}"]
    f = [x.replace("V", "F") for x in d + r]
    if o.kind == "block":
        return [f"FMOVQ\t{o.offset or ''}({r[0]}), {f[0]}"]
    advance = STRIDE if id(o) in post else 0
    address, suffix = pointers["R1" if o.kind == "store" else "R0"].text(o.offset - stage * STRIDE, advance), ".P" if advance else ""
    if o.kind == "header":
        return [f"LDP{suffix}\t{address}, ({d[0]}, {d[1]})"]
    if o.kind == "length":
        return [f"FMOVQ{suffix}\t{address}, {f[0]}"]
    return [f"FSTPQ{suffix}\t({f[0]}, {f[1]}), {address}" if len(f) == 2 else f"FMOVQ{suffix}\t{f[0]}, {address}"]


out = []


def emit(*lines):
    out.extend("\t" + x for x in lines)


def label(name):
    out.append(name + ":")


def note(text):
    out.append("\n\t// " + text)


def add(n, r):
    if n:
        emit(f"ADD\t${n}, {r}" if n > 0 else f"SUB\t${-n}, {r}")


def constants(limit):
    if limit == 16:
        emit("FLDPQ\t96(R3), (F0, F1)", "FLDPQ\t128(R3), (F2, F3)", "FMOVQ\t160(R3), F4")
    else:
        emit(*[f"FLDPQ\t{32 * i - 128}(R3), (F{2 * i}, F{2 * i + 1})" for i in range(4)])


def compare(limit, regs, condition=None):
    """sets the condition LS if no length exceeds the limit (and the condition holds)"""
    bound = "$16" if limit == 16 else "R23"  # CCMP takes constants up to 31; the assembler does not complain about others
    emit(f"CCMP\t{condition}, {regs[0]}, {bound}, $2" if condition else f"CMP\t{bound}, {regs[0]}")
    emit(*[f"CCMP\tLS, {r}, {bound}, $2" for r in regs[1:]])


def loop(limit, name):
    """R0, R1: headers and states of a group of four keys that are not longer than the limit, R2: keys left"""
    unit, ops, group = keys(limit, 2), [], []
    groups = sum(o.kind == "pair" for o in unit) // 2
    for k in range(2):  # two units per pass, because the values live longer than one unit
        copy, rename = {}, lambda x: x if x in CONST[limit] else f"{x}.{k}"
        for o, g in zip(unit, SCHEDULE[limit]):
            shift = 48 * k if o.kind in ("header", "length", "store") else 0
            copy[id(o)] = Op(o.kind, tuple(map(rename, o.out)), [rename(x) for x in o.ins], o.offset + shift, o.dead and rename(o.dead), tuple(copy[id(a)] for a in o.after))
            ops.append(copy[id(o)])
            group.append(g + k * groups)
    seq = order(ops, group, 2 * groups)
    assert {s for _, s in seq} == {0, 1}
    lengths = [f"rl{i}.{k}" for k in range(2) for i in range(2)]
    reg = allocate(seq, CONST[limit], lengths)
    lengths = [reg[x] for x in lengths]
    base, post = {}, set()
    for r, kinds in (("R0", ("header", "length")), ("R1", ("store",))):
        memory = [(o, o.offset - s * STRIDE) for o, s in seq if o.kind in kinds]
        post.add(id(memory[-1][0]))  # the last access advances the pointer
        base[r] = memory[-1][1]

    def stage(s, pointers):
        for o, t in seq:
            if t == s:
                emit(*instruction(o, reg, s, pointers, ()))

    label(name)
    constants(limit)
    note("start the first four keys")
    stage(0, dict(R0=Pointer("R0"), R1=Pointer("R1")))
    for r in base:
        add(STRIDE + base[r], r)
    emit("SUBS\t$8, R2", f"BLT\t{name}Last")
    note("finish four keys and start four")
    out.append("\tPCALIGN\t$64")
    label(name + "Loop")
    pointers = {r: Pointer(r, base[r]) for r in base}
    for o, s in seq:
        emit(*instruction(o, reg, s, pointers, post))
    emit("SUBS\t$4, R2")
    compare(limit, lengths, "GE")
    if limit == 16:
        emit(f"BLS\t{name}Loop")
    else:
        emit(f"BHI\t{name}End")
        compare(16, lengths)
        emit(f"BHI\t{name}Loop")  # four short keys: the other loop is faster
        label(name + "End")
    note("the keys that have begun: finish them, or drop them if one is too long")
    compare(limit, lengths)
    emit(f"BHI\t{name}Drop")
    label(name + "Last")
    stage(1, {r: Pointer(r, base[r]) for r in base})
    for r in base:
        add(-base[r], r)
    emit("ADD\t$4, R2", "B\tnext")
    label(name + "Drop")
    for r in base:
        add(-STRIDE - base[r], r)
    emit("ADD\t$8, R2", "B\tgroup\n")


def single():
    """one key of at most 64 bytes; the header is at -24(R0)"""
    ops = keys(64, 1)
    pred, lat = predecessors(ops), dict(header=0, end=1, select=2, length=5, block=5, pair=2, eor=2, ext=2, store=0)
    height = {}
    for i in reversed(range(len(ops))):
        height[i] = lat[ops[i].kind] + max([height[j] for j in range(len(ops)) if i in pred[j]], default=0)
    done, seq = set(), []
    while len(done) < len(ops):
        i = max((i for i in range(len(ops)) if i not in done and pred[i] <= done), key=lambda i: (height[i], -i))
        done.add(i)
        seq.append((ops[i], 0))
    reg = allocate(seq, CONST[64], fixed=dict(rp0="R5", rl0="R6"))
    for o, _ in seq:
        if o.kind != "header":
            emit(*instruction(o, reg, 0, dict(R0=Pointer("R0", 24), R1=Pointer("R1")), ()))


def pair(d, k):
    emit(f"AESE\tV{k}.B16, V{d}.B16", f"AESMC\tV{d}.B16, V{d}.B16")


def eor(d, a, b):
    emit(f"VEOR\tV{b}.B16, V{a}.B16, V{d}.B16")


out.append("""// Code generated by csrc/gen.py; DO NOT EDIT.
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

// V is CryptedPi of the original, C[i] = AESMC(AESE(V[i], 0)).
// 0x00: C[0-7]
// 0x80: C[i]^V[i] for i = 0, 1, 2, 4, 5, 6: takes the place of a missing block
// 0xe0: C[3], V[2], C[0]^V[1], C[4]^C[7], C[5]^V[6]: keys of at most 16 bytes""")
for i, c in enumerate(TABLE):
    out.append(f"DATA hashKeys<>+{16 * i:#04x}(SB)/8, $0x{VALUE[c][0]:016x}")
    out.append(f"DATA hashKeys<>+{16 * i + 8:#04x}(SB)/8, $0x{VALUE[c][1]:016x}")
out.append(f"GLOBL hashKeys<>(SB), NOPTR|RODATA, ${16 * len(TABLE)}\n")
out.append(f"// func {NAME}(data *[]byte, states *[3]uint64, length int)")
out.append(f"TEXT ·{NAME}(SB), NOSPLIT, $0-24")
emit("MOVD\tdata+0(FP), R0", "MOVD\tstates+8(FP), R1", "MOVD\tlength+16(FP), R2")
emit("MOVD\t$hashKeys<>+0x80(SB), R3", "ADD\t$48, R3, R4", "CMP\t$4, R2", "BGE\tgroups")
LENGTHS = ["R6", "R8", "R10", "R12"]


def headers(offset=0):
    emit(*[f"LDP\t{24 * i + offset or ''}(R0), (R{5 + 2 * i}, R{6 + 2 * i})" for i in range(4)])


label("few")
emit("CMP\t$1, R2", "BLT\tdone", "MOVD\tR2, R22", "MOVD\tZR, R2")
note("R22 keys, one by one; R2 keys after them")
label("begin")
constants(64)
label("one")
emit("LDP.P\t24(R0), (R5, R6)", "CMP\t$64, R6", "BHI\tlong")
single()
emit("ADD\t$24, R1", "SUBS\t$1, R22", "BNE\tone", "CBNZ\tR2, next", "RET\n")
label("groups")
emit("MOVD\t$64, R23")
label("group")
headers()
compare(16, LENGTHS)
emit("BLS\tshort")
compare(64, LENGTHS)
emit("BLS\tmedium")
emit("SUB\t$4, R2", "MOVD\t$4, R22", "B\tbegin\n")
loop(16, "short")
loop(64, "medium")
label("next")
emit("CMP\t$4, R2", "BGE\tgroup", "CMP\t$3, R2", "BNE\tfew")
note("Three keys are left. If they are short, four at once are faster: hash the key before them again.")
headers(-24)
compare(16, LENGTHS)
emit("BHI\tfew", "SUB\t$24, R0", "SUB\t$24, R1", "MOVD\t$4, R2", "B\tshort\n")
label("long")
note("One or more blocks of 64 bytes, up to three of 16 bytes, the last 16 bytes. AESE does the exclusive or with a block.")
emit("SUB\t$1, R6, R7", "ADD\tR6, R5, R8", "LSR\t$6, R7", "FLDPQ.P\t32(R5), (F24, F25)", "FLDPQ.P\t32(R5), (F26, F27)", "SUB\t$16, R8")
emit("VEOR\tV31.B16, V31.B16, V31.B16", "SUBS\t$1, R7", "BNE\tblocks")
emit("FMOVQ\t-16(R5), F19", "FMOVQ\t-16(R5), F23")
for i in (0, 1, 2, 4, 5, 6):
    eor(16 + i, i, 24 + i % 4)
pair(19, 3)
pair(23, 7)
label("rest")
for i in range(3):
    emit("CMP\tR5, R8", "BLS\ttail", "FMOVQ.P\t16(R5), F24")
    pair(16 + i, 31)
    pair(20 + i, 31)
    eor(16 + i, 16 + i, 24)
    eor(20 + i, 20 + i, 24)
label("tail")
emit("FMOVQ\t(R8), F24", "FMOVD\t-16(R0), F25")  # length
eor(23, 23, 24)
pair(19, 24)
pair(16, 31)
pair(20, 31)
eor(16, 16, 17)
pair(19, 18)
pair(21, 31)
pair(20, 23)
eor(17, 19, 16)
pair(19, 16)
eor(21, 21, 22)
eor(18, 19, 17)
pair(19, 17)
eor(20, 20, 21)
eor(22, 19, 18)
pair(19, 18)
eor(19, 19, 22)
emit("VEXT\t$8, V19.B16, V19.B16, V18.B16")
eor(19, 19, 18)
eor(19, 19, 25)
emit("FMOVQ\tF19, (R1)", "FMOVQ\tF20, 8(R1)", "ADD\t$24, R1", "SUBS\t$1, R22", "BNE\tone", "CBNZ\tR2, next", "RET\n")
label("blocks")
emit("FLDPQ\t-64(R5), (F16, F17)", "FLDPQ\t-32(R5), (F18, F19)", "FLDPQ\t-64(R5), (F20, F21)", "FLDPQ\t-32(R5), (F22, F23)")
for i in range(8):
    pair(16 + i, i)
emit("FLDPQ.P\t32(R5), (F24, F25)", "FLDPQ.P\t32(R5), (F26, F27)", "SUBS\t$1, R7", "BEQ\tlastBlock")
out.append("\tPCALIGN\t$32")
label("block")
for i in range(8):
    pair(16 + i, 24 + i % 4)
emit("FLDPQ.P\t32(R5), (F24, F25)", "FLDPQ.P\t32(R5), (F26, F27)", "SUBS\t$1, R7", "BNE\tblock")
label("lastBlock")
pair(19, 27)
pair(23, 27)
for i in (0, 1, 2, 4, 5, 6):
    eor(16 + i, 16 + i, 24 + i % 4)
emit("B\trest\n")
label("done")
emit("RET")
print("\n".join(out))
