"""Writes distributeForward and distributeBackward for 64, 128 and 256-bit items.

usage: gen.py forward|backward 64|128|256

Both directions share one scheme. L is the number of items < pivot so far, i
the number of items seen. Every item is stored once, at

    (item < pivot ? C : M - i*size) + L*size

Forward:  C = first item scanned, M = last scratch slot.
Backward: C = first scratch slot, M = first item scanned (the last of the range).
Items are handled in blocks while a whole block of items and of scratch slots is
left; larger blocks gave nothing.
The loop conditions avoid the flags, because cmp, csel and cinc share two units.
"""
import sys

fwd = sys.argv[1] == "forward"
bits = int(sys.argv[2])
size = bits // 8
block_items = 8 if bits == 64 else 4
lg = {8: 3, 16: 4, 32: 5}[size]
name = "distribute%s%d" % ("Forward" if fwd else "Backward", bits)
fields = {64: None, 128: ["hi", "lo"], 256: list("abcd")}[bits]
typ = "[]uint64" if bits == 64 else "[]struct{%s}" % "; ".join(f + " uint64" for f in fields)

out = []
def e(s): out.append("\t" + s if not s.endswith(":") else s)

# registers
D, C, M, N, Z, L, RD = "R0", "R1", "R2", "R3", "R4", "R5", "R6"
P = ["R7", "R8", "R9", "R10"]
LO, LIMIT, HI = "R11", "R12", "R13"
slow = []

def item(j, off):
    """One item at off(RD); M%d is its other destination."""
    m = M if j == 0 else ["", "R14", "R15", "R16"][j % 4] if j % 4 else "R14"
    if j: e("SUB\t$%d, %s, %s" % (j * size, M, m))
    a = "R17"
    if bits == 64:
        v = "R%d" % (19 + j)
        e("CMP\t%s, %s" % (P[0], v))
        e("CSEL\tLO, %s, %s, %s" % (C, m, a))
        e("MOVD\t%s, (%s)(%s<<3)" % (v, a, L))
    elif bits == 128:
        h, l = ["R19", "R21", "R23", "R25"][j], ["R20", "R22", "R24", "R26"][j]
        e("LDP\t%d(%s), (%s, %s)" % (off, RD, h, l))
        e("CMP\t%s, %s" % (P[1], l))
        e("SBCS\t%s, %s, ZR" % (P[0], h))
        e("CSEL\tLO, %s, %s, %s" % (C, m, a))
        e("ADD\t%s<<4, %s, %s" % (L, a, a))
        e("STP\t(%s, %s), (%s)" % (h, l, a))
    else:
        k = ["R19", "R20", "R21", "R22"][j]
        f = 2 * j
        lab = "%s%d" % ("tie" if block else "tieone", j)
        e("MOVD\t%d(%s), %s" % (off, RD, k))
        e("FLDPQ\t%d(%s), (F%d, F%d)" % (off, RD, f, f + 1))
        e("CMP\t%s, %s" % (P[0], k))
        e("BEQ\t%s" % lab)
        e(lab.replace("tie", "less") + ":")
        e("CSEL\tLO, %s, %s, %s" % (C, m, a))
        e("ADD\t%s<<5, %s, %s" % (L, a, a))
        e("FSTPQ\t(F%d, F%d), (%s)" % (f, f + 1, a))
        slow.append((lab, off))
    e("CINC\tLO, %s, %s" % (L, L))

sign = 1 if fwd else -1
e("MOVD\tdata_base+0(FP), " + D)
e("MOVD\tscratch_base+24(FP), " + (M if fwd else C))
e("MOVD\tlimit+48(FP), " + LIMIT)
e("MOVD\tlo+56(FP), " + LO)
e("MOVD\thi+64(FP), " + HI)
e("SUB\t%s, %s, %s" % (LO, HI, N))
if fwd:
    e("ADD\t$1, " + N)
    e("SUB\t$1, %s, R14" % LIMIT)
    e("ADD\t%s<<%d, %s, %s\t// first item to scan" % (LO, lg, D, RD))
    e("ADD\tR14<<%d, %s, %s\t// last scratch slot" % (lg, M, M))
    e("MOVD\t%s, %s" % (RD, C))
else:
    e("MOVD\t%s, %s" % (HI, "R14"))
    e("CMP\t$0, " + N)
    e("BLE\tempty")
    e("ADD\t%s<<%d, %s, %s\t// first item to scan" % (HI, lg, D, RD))
    e("MOVD\t%s, %s" % (RD, M))
if bits == 64: e("MOVD\t(%s), %s" % (D, P[0]))
else: e("LDP\t(%s), (%s, %s)" % (D, P[0], P[1]))
if bits == 256: e("LDP\t16(%s), (%s, %s)" % (D, P[2], P[3]))
# Forward: Z + L = limit - i + L, free scratch slots. Backward: Z - L = limit - L.
e("MOVD\t%s, %s\t// Z %s L: free scratch slots" % (LIMIT, Z, "+" if fwd else "-"))
e("MOVD\tZR, " + L)
def slots(d): e(("ADD" if fwd else "SUB") + "\t%s, %s, %s" % (L, Z, d))
def enough():
    slots("R17")
    e("SUB\t$%d, %s, R19" % (block_items, N))
    e("SUB\t$%d, R17, R17" % block_items)
    e("ORR\tR19, R17, R17")
enough()
e("TBNZ\t$63, R17, one")
e("PCALIGN\t$64")
e("loop:")
block = True
if bits == 64:
    r = ["R%d" % (19 + k) for k in range(8)]
    for j in range(0, 8, 2):
        if fwd: e("LDP\t%d(%s), (%s, %s)" % (8 * j, RD, r[j], r[j + 1]))
        else: e("LDP\t%d(%s), (%s, %s)" % (-8 * j - 8, RD, r[j + 1], r[j]))
for j in range(block_items): item(j, sign * j * size)
e("%s\t$%d, %s" % ("ADD" if fwd else "SUB", block_items * size, RD))
e("SUB\t$%d, %s" % (block_items * size, M))
e("SUB\t$%d, %s" % (block_items, N))
if fwd: e("SUB\t$%d, %s" % (block_items, Z))
enough()
e("TBZ\t$63, R17, loop")
e("CBZ\t%s, done" % N)
slots("R17")
e("CBZ\tR17, done")
e("one:")
block = False
if bits == 64: e("MOVD\t(%s), R19" % RD)
item(0, 0)
e("%s\t$%d, %s" % ("ADD" if fwd else "SUB", size, RD))
e("SUB\t$%d, %s" % (size, M))
e("SUB\t$1, " + N)
if fwd: e("SUB\t$1, " + Z)
e("CBZ\t%s, done" % N)
slots("R17")
e("CBNZ\tR17, one")
e("done:")
if fwd:
    e("ADD\t%s, %s, R14" % (L, LO))
    e("SUB\t$1, R14, R14")
else:
    e("ADD\t%s, %s, R14" % (N, LO))
    e("ADD\t%s, R14, R14" % L)
    e("empty:")
e("MOVD\tR14, ret+72(FP)")
e("RET")
for lab, off in slow:
    e(lab + ":")
    e("LDP\t%d(%s), (R24, R25)" % (off + 16, RD))
    e("MOVD\t%d(%s), R23" % (off + 8, RD))
    e("CMP\t%s, R25" % P[3])
    e("SBCS\t%s, R24, ZR" % P[2])
    e("SBCS\t%s, R23, ZR" % P[1])
    e("B\t" + lab.replace("tie", "less"))

print("// Code generated by csrc/gen.py; DO NOT EDIT.\n//go:build arm64\n// +build arm64\n\n#include \"textflag.h\"\n")
print("// func %s(data %s, scratch %s, limit int, lo int, hi int) int" % (name, typ, typ))
print("TEXT ·%s(SB), NOSPLIT, $0-80" % name)
print("\n".join(out))
