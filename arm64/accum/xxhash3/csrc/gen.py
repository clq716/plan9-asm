#!/usr/bin/env python3
"""Generates accumNEON_arm64.s:  python3 csrc/gen.py > accumNEON_arm64.s

All sums are modulo 2^64, so the 128 lane products of a 1024-byte block may be
computed in any order. Two things make the schedule below fast on the 920B:

* Lanes 4-7 of the last SCALAR stripes of a block run on the integer pipes, so
  that the vector pipes and the six-wide front end are about equally full.
* The order of the vector instructions matters. In a loop over one stripe
  without loads, 16 of them took 4.8 cycles as eor, add, uzp, umlal groups and
  4.2 cycles interleaved as umlal, add, eor, uzp. The interleaving is a software
  pipeline of depth three over items of 32 bytes.
"""
NAME = "accumNEON"
SCALAR = 10     # stripes of a block whose lanes 4-7 are scalar; 8-11 measure within 3%
SPREAD = 1.2    # the scalar instructions end after 1/SPREAD of the vector ones
PATTERN = "MAEU"  # umlal, add, eor, uzp; umlal must precede eor
FIRST = 16 - SCALAR

out = []


def p(s):
    out.append(s if not s or s.endswith(":") or s.startswith("TEXT") else "\t" + s)


def word(w, text):
    p(f"WORD $0x{w:08x} // {text}")


def umlal(d, n, m, hi=0):
    t = "4s" if hi else "2s"
    word(0x2EA08000 | hi << 30 | m << 16 | n << 5 | d, f"umlal{'2' if hi else ''} v{d}.2d, v{n}.{t}, v{m}.{t}")


def mul4s(d, n, m):
    word(0x4EA09C00 | m << 16 | n << 5 | d, f"mul v{d}.4s, v{n}.4s, v{m}.4s")


def eor(a, b, d):
    p(f"VEOR V{a}.B16, V{b}.B16, V{d}.B16")


def add(a, b, d):
    p(f"VADD V{a}.D2, V{b}.D2, V{d}.D2")


def uzp(k, lo, hi, d):
    p(f"VUZP{k} V{hi}.S4, V{lo}.S4, V{d}.S4")


def at(off, reg):
    return f"{off}({reg})" if off else f"({reg})"


def ldpq(off, reg, a, b):
    p(f"FLDPQ {at(off, reg)}, (F{a}, F{b})")


def ldrq(off, reg, a):
    p(f"FMOVQ {at(off, reg)}, F{a}")


PRIME = 16
KEYS = {o: 15 + o for o in range(2, 17)}  # dword offset -> V17-V31
D = (8, 9)
X = ((10, 11), (12, 13))
T = (14, 15)


class Item:
    """32 bytes of data for the accumulators in V{j}, V{j+1}.

    load() loads the data, k are two key registers or (offset, base) pairs.
    """

    def __init__(self, j, load, k, d=D):
        self.j, self.load, self.k, self.d = j, load, k, d


class Pipeline:
    def __init__(self):
        self.n, self.old = 0, [None, None]

    def slot(self, it):
        """Start item it, multiply the item before last, regroup the last one."""
        par, (p2, p1) = self.n & 1, self.old
        if it:
            it.load()
        for i in (0, 1):
            for c in PATTERN:
                if c == "M" and p2:
                    umlal(p2.j + i, T[par], X[par][1], i)
                if c == "A" and it and it.d == D:
                    add(it.d[i], 4 + it.j + i, 4 + it.j + i)
                if c == "E" and it:
                    k = it.k[i]
                    if isinstance(k, tuple):
                        ldrq(*k, X[par][i])
                        k = X[par][i]
                    eor(it.d[i], k, X[par][i])
                if c == "U" and p1:
                    uzp(i + 1, *X[1 - par], X[1 - par][1] if i else T[1 - par])
        self.n, self.old = self.n + 1, [p1, it]


def fold():
    """Add the data sums V4-V7 to V0-V3 with the two lanes swapped."""
    for j in range(4):
        p(f"VEXT $8, V{4+j}.B16, V{4+j}.B16, V{4+j}.B16")
    for j in range(4):
        add(4 + j, j, j)


REGS = [5, 6, 7, 8, 9, 10, 11, 21, 22, 25, 26]
_o = list(range(FIRST + 4, 23))
_extra = max(0, len(_o) - len(REGS))
_o = _o[(_extra + 1) // 2:len(_o) - _extra // 2]
SK = dict(zip(_o, REGS))
SUM = [12, 13, 14, 15]


def scalar_item(n, j):
    """Lanes j, j+1 of stripe n; R4 = R1 + 1024."""
    s0, s1 = SUM[j - 4:j - 2]
    off = 64 * n + 8 * j
    p(f"LDP {off-1024}(R4), (R16, R17)" if off >= 512 else f"LDP {off}(R1), (R16, R17)")
    for o, d, t in ((n + j, 16, 19), (n + j + 1, 17, 20)):
        if o not in SK:
            p(f"MOVD {8*o}(R2), R{t}")
        p(f"EOR R{SK.get(o, t)}, R{d}, R{t}")
    if n == FIRST:  # the sums start with the first pair of data words
        p(f"LSR $32, R19, R{s0}")
        p(f"LSR $32, R20, R{s1}")
        p(f"UMADDL R{s0}, R17, R19, R{s0}")
        p(f"UMADDL R{s1}, R16, R20, R{s1}")
    else:
        p(f"ADD R17, R{s0}, R{s0}")
        p(f"ADD R16, R{s1}, R{s1}")
        p("LSR $32, R19, R17")
        p("LSR $32, R20, R16")
        p(f"UMADDL R17, R{s0}, R19, R{s0}")
        p(f"UMADDL R16, R{s1}, R20, R{s1}")


def block():
    global out
    keep, out = out, []
    pipe = Pipeline()
    for n in range(16):
        for j in (0, 2) if n < FIRST else (0,):
            d = (4 + j, 5 + j) if n == 0 else D
            k = [KEYS.get(o, (8 * o, "R2")) for o in (n + 2 * j, n + 2 * j + 2)]
            pipe.slot(Item(j, lambda: ldpq(64 * n + 16 * j, "R1", *d), k, d))
    pipe.slot(None)
    pipe.slot(None)
    vec, out = out, []
    for n in range(FIRST, 16):
        for j in (4, 6):
            scalar_item(n, j)
    sca, out = out, keep
    p("ADD $1024, R1, R4")
    k = 0
    for i, v in enumerate(vec):
        while k < len(sca) and k * len(vec) * SPREAD <= i * len(sca):
            out.append(sca[k])
            k += 1
        out.append(v)
    out += sca[k:]
    p("FMOVD R12, F8")
    p("FMOVD R14, F9")
    p("VMOV R13, V8.D[1]")
    p("VMOV R15, V9.D[1]")
    add(8, 2, 2)
    add(9, 3, 3)
    fold()
    # acc = (acc ^ acc>>47 ^ key[128:]) * prime, as lo*prime + (hi*prime << 32)
    ldpq(144, "R2", 4, 5)
    ldrq(176, "R2", 6)
    ldrq(0, "R3", 7)
    keys = [KEYS[16], 4, 5, 6]
    for j in (0, 2):
        p(f"VUSHR $47, V{j}.D2, V8.D2")
        p(f"VUSHR $47, V{j+1}.D2, V9.D2")
        eor(keys[j], j, j)
        eor(keys[j + 1], j + 1, j + 1)
        eor(8, j, j)
        eor(9, j + 1, j + 1)
        uzp(1, j, j + 1, 10)
        mul4s(j, j, 7)
        mul4s(j + 1, j + 1, 7)
        umlal(j, 10, PRIME)
        umlal(j + 1, 10, PRIME, 1)


def last_stripe(pipe, first=False):
    """All eight lanes of one stripe with the key read from memory."""
    for j in (0, 2):
        k = (25 + j, 26 + j)
        d = (4 + j, 5 + j) if first else D

        def load():
            ldpq(16 * j, "R4", *k)
            ldpq(16 * j, "R24", *d)
        pipe.slot(Item(j, load, k, d))


p(f"TEXT ·{NAME}(SB), NOSPLIT, $0-32")
p("MOVD acc+0(FP), R0")
p("MOVD xinput+8(FP), R1")
p("MOVD xsecret+16(FP), R2")
p("MOVD len+24(FP), R19")
p("CBZ R19, done")
ldpq(0, "R0", 0, 1)
ldpq(32, "R0", 2, 3)
p("ADD R19, R1, R24")
p("CMP $1024, R19")
p("BLS stripes")
p("")
p("// R23 = number of 1024-byte blocks followed by more data")
p("SUB $1, R19, R23")
p("LSR $10, R23, R23")
p("MOVD $prime<>(SB), R3")
p("MOVD $0x9e3779b1, R4")
p(f"VDUP R4, V{PRIME}.S4")
for o in (2, 6, 10):
    ldpq(8 * o, "R2", KEYS[o], KEYS[o + 2])
p("ADD $8, R2, R4")
for o in (3, 7, 11):
    ldpq(8 * o - 8, "R4", KEYS[o], KEYS[o + 2])
ldpq(112, "R2", KEYS[14], KEYS[16])
ldrq(120, "R2", KEYS[15])
ks = sorted(SK)
for a, b in zip(ks[::2], ks[1::2]):
    p(f"LDP {8*a}(R2), (R{SK[a]}, R{SK[b]})")
if len(ks) % 2:
    p(f"MOVD {8*ks[-1]}(R2), R{SK[ks[-1]]}")
p("")
p("PCALIGN $64")
p("block:")
block()
p("ADD $1024, R1, R1")
p("SUBS $1, R23, R23")
p("BNE block")
p("SUB R1, R24, R19")
p("")
p("stripes:")
p("// R19 = 1..1024 bytes left at R1, R24 = end of the data")
p("ADD $121, R2, R4")
p("SUB $64, R24, R24")
p("SUB $1, R19, R19")
p("LSR $6, R19, R19")
p("CBZ R19, single")
pipe = Pipeline()
held = {}  # key dword offset -> register; stripe n+2 reuses three of the four
for n in range(15):
    for o in range(n, n + 8, 2):
        if o not in held:
            held[o] = 17 + (o // 2) % 4 * 2 + o % 2
            held.pop(o - 8, None)
            if n > 1:
                ldrq(8 * o, "R2", held[o])
    if n < 2:
        base = "R2"
        if n:
            p("ADD $8, R2, R3")
            base = "R3"
        ldpq(0, base, held[n], held[n + 2])
        ldpq(32, base, held[n + 4], held[n + 6])
    for j in (0, 2):
        k = [held[n + 2 * j], held[n + 2 * j + 2]]
        d = (4 + j, 5 + j) if n == 0 else D
        pipe.slot(Item(j, lambda: ldpq(64 * n + 16 * j, "R1", *d), k, d))
    if n < 14:
        p("SUBS $1, R19, R19")
        p("BEQ last")
p("")
p("last:")
last_stripe(pipe)
pipe.slot(None)
pipe.slot(None)
p("")
p("store:")
fold()
p("FSTPQ (F0, F1), (R0)")
p("FSTPQ (F2, F3), 32(R0)")
p("")
p("done:")
p("RET")
p("")
p("single:")
pipe = Pipeline()
last_stripe(pipe, True)
pipe.slot(None)
pipe.slot(None)
p("B store")

print(f'''// Code generated by csrc/gen.py. DO NOT EDIT.

#include "textflag.h"

DATA prime<>+0(SB)/8, $0x9e3779b100000000
DATA prime<>+8(SB)/8, $0x9e3779b100000000
GLOBL prime<>(SB), RODATA|NOPTR, $16

// func {NAME}(acc *[8]uint64, xinput, xsecret unsafe.Pointer, len uintptr)
//
// A stripe adds data[i^1] + lo32(data[i]^key[i]) * hi32(data[i]^key[i]) to acc[i].
//
//   V0-V3    acc
//   V4-V7    sum of the data vectors, unswapped; swapped once per block
//   V8-V15   data, data^key and its regrouped halves of up to three items
//   V16      prime32_1 in every 32-bit lane
//   V17-V31  key vectors at byte offsets 16, 24, ... 128 (stripe n uses 8n, 8n+16, 8n+32, 8n+48)
//   R12-R15  lanes 4-7 of stripes {FIRST}-15; most of their key words are in R5-R11, R21, R22, R25, R26''')
print("\n".join(out))
