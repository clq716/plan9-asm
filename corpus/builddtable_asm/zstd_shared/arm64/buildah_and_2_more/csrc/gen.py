#!/usr/bin/env python3
"""buildDtable_asm for Kunpeng 920B: gen.py [ext] [check]

ext    the context has a table with the upper parts of the entries (otherwise only four bytes of an entry are written)
check  this version reports a state that leads to itself without reading bits (error 3)

1. Every symbol gets a record: its state counter << 16 and its entry without the variable parts. The symbols are
   laid down one after the other with 16-byte stores.
2. Position j of that order owns state j*step, so state u belongs to position u*inv with inv = 1/step (modulo the
   size). The highest states belong to the symbols with probability -1: their positions are marked and the other
   symbols are moved up by the number of marks before them.
3. The states are filled in order, four at a time. The order is there twice, so that four positions need one index.

Input that is not a complete distribution (and with "check" the one that gives error 3), tables with other sizes
than 16-512, more than 64 symbols or entries with bits where the result goes are left to the official code, which
follows as the slow path and gives the same errors and partial results.
"""
import re
import sys

EXT, CHECK = "ext" in sys.argv, "check" in sys.argv
SYMS = 64
LAY = 16                 # symbols in the order of the distribution, twice
MARK = LAY + 512 + 64    # positions of the symbols with -1; these use the second half of LAY
FULL = MARK + 512 + 32   # the order with the symbols with -1, twice
LOW = FULL + 1024 + 16   # the symbols with -1
REC = LOW + SYMS + 16    # state counter << 16, entry
FRAME = REC + 16 * SYMS + 8
s, ctx, state, norm, dt, ext, size, tl, n = "R0", "R1", "R2", "R3", "R4", "R5", "R6", "R7", "R8"
i, lay, end, low, c, p, acc, sizef, mask, k = "R9", "R10", "R11", "R12", "R13", "R14", "R15", "R16", "R17", "R19"
lo0, rec, base = "R20", "R21", "R7"
T = ["R22", "R23", "R24", "R25", "R26"]
out = []


def a(*lines):
    for l in lines:
        out.append(l if not l or l.endswith(":") or l[0] in "#T\t/" else "\t" + l)


def note(text):
    a("", "\t// " + text)


a('#include "textflag.h"', "", "// func buildDtable_asm(s *fseDecoder, ctx *buildDtableAsmContext) int", f"TEXT ·buildDtable_asm(SB), ${FRAME}-24")
a(f"MOVD s+0(FP), {s}", f"MOVD ctx+8(FP), {ctx}", f"MOVHU 4096({s}), {n}", f"MOVBU 4098({s}), {tl}", f"MOVD ({ctx}), {state}", f"MOVD 8({ctx}), {norm}", f"MOVD 16({ctx}), {dt}")
if EXT:
    a(f"MOVD 24({ctx}), {ext}")
a(f"SUB $1, {n}, {T[0]}", f"CMP ${SYMS - 1}, {T[0]}", "BHI slow", f"SUB $4, {tl}, {T[0]}", f"CMP $5, {T[0]}", "BHI slow", f"MOVD $1, {size}", f"LSL {tl}, {size}, {size}", f"LSL $16, {size}, {sizef}")
note("Lay down the symbols that own positions, list those with -1. The state table gets its final values.")
e, nx = T[0], T[1]
a(f"MOVD ${LAY}(RSP), {lay}", f"ADD {size}, {lay}, {end}", f"MOVD ${LOW}(RSP), {low}", f"MOVD {low}, {lo0}", f"MOVD ${REC}(RSP), {rec}", f"MOVD ZR, {i}", "VEOR V0.B16, V0.B16, V0.B16", "VMOVI $1, V1.B16")
a(f"MOVD ZR, {acc}" if EXT else f"NEG {sizef}, {e}")
a("symbol:", f"MOVH.P 2({norm}), {c}", f"CMN $1, {c}", "BLT slow", f"CSEL NE, {c}, ZR, {p}", f"CSNEG NE, {c}, {c}, {c}", f"MOVB {i}, ({low})", f"CINC EQ, {low}, {low}", f"LSL $1, {c}, {nx}", f"MOVH.P {nx}, 2({state})", f"LSL $16, {c}, {nx}")
if EXT:
    a(f"MOVD.P 8({ext}), {e}", f"ORR {e}, {acc}, {acc}", f"SUB {sizef}, {e}, {e}")
a(f"STP.P ({nx}, {e}), 16({rec})")
if not EXT:
    a(f"ADD $256, {e}, {e}")
if CHECK:
    a(f"CMP {size}, {c}", "BEQ slow")
a(f"FMOVQ F0, ({lay})", f"FMOVQ F0, 16({lay})", f"FMOVQ F0, 32({lay})", f"ADD {p}, {lay}, {k}", f"CMP {end}, {k}", "BHI slow", f"CMP $48, {p}", "BHI long",
  "laid:", f"MOVD {k}, {lay}", f"ADD $1, {i}, {i}", "VADD V1.B16, V0.B16, V0.B16", f"CMP {n}, {i}", "BLO symbol")
note("The positions must add up to the size of the table.")
m = T[1]
a(f"SUB {lo0}, {low}, {m}", f"ADD {m}, {lay}, {T[0]}", f"CMP {end}, {T[0]}", "BNE slow")
if EXT:
    a(f"MOVD $0xffff00ff, {T[0]}", f"TST {T[0]}, {acc}", "BNE slow")
x, step, t = acc, i, T[0]
a(f"SUB $1, {size}, {mask}", f"MOVD $47, {T[2]}", f"SUB {tl}, {T[2]}, {base}", f"MOVD ${REC}(RSP), {rec}", f"LSR $1, {size}, {step}", f"ADD {size}>>3, {step}, {step}", f"ADD $3, {step}, {step}", f"MOVD {step}, {x}")
for _ in range(2):  # 3, 6, 12 bits
    a(f"MUL {step}, {x}, {t}", f"MOVD $2, {T[2]}", f"SUB {t}, {T[2]}, {t}", f"MUL {t}, {x}, {x}")
b = ["R9", "R10", "R11", "R12"]
x4 = "R13"
a(f"MOVD ${LAY}(RSP), {b[0]}", f"CBNZ {m}, holes", f"MOVD {b[0]}, {k}", "copy:", f"FLDPQ ({k}), (F2, F3)", f"ADD {size}, {k}, {t}", f"ADD $32, {k}, {k}", f"CMP {end}, {k}", f"FSTPQ (F2, F3), ({t})", "BLO copy")
note("State u belongs to position u*x.")
a("fill:")
for j in range(1, 4):
    a(f"ADD {x}, {k if j > 1 else 'ZR'}, {k}", f"AND {mask}, {k}, {k}", f"ADD {k}, {b[0]}, {b[j]}")
a(f"LSL $2, {x}, {x4}", f"MOVD ZR, {k}", "PCALIGN $32", "states:")
for j in range(4):
    a(f"MOVBU ({b[j]})({k}), {T[j]}")
a(f"ADD {x4}, {k}, {k}", f"SUBS $4, {size}, {size}", f"AND {mask}, {k}, {k}")
q, nx, e, nb, up = "R0", "R1", "R2", "R3", "R26"
for j in range(4):
    a(f"ADD {T[j]}<<4, {rec}, {q}", f"LDP ({q}), ({nx}, {e})", f"ADD $65536, {nx}, {up}", f"CLZ {nx}, {nb}", f"STP ({up}, {e}), ({q})", f"SUB {base}, {nb}, {nb}", f"LSL {nb}, {nx}, {nx}", f"ADD {nb}, {e}, {e}", f"ADD {nx}, {e}, {e}", f"{'MOVD' if EXT else 'MOVW'}.P {e}, 8({dt})")
a("BNE states", "MOVD ZR, ret+16(FP)", "RET")

note("Mark the positions of the highest states.")
w, src, dst, dst2, ones, q = "R0", "R1", "R3", "R12", "R14", "R2"
a("holes:", f"MOVD ${MARK}(RSP), {src}", "VEOR V0.B16, V0.B16, V0.B16", f"ADD {size}, {src}, {t}", f"MOVD {src}, {w}", "clear:", f"FSTPQ.P (F0, F0), 32({w})", f"CMP {t}, {w}", "BLO clear",
  f"MOVD ZR, {k}", f"MOVD {m}, {t}", f"MOVD $1, {w}", "mark:", f"SUB {x}, {k}, {k}", f"AND {mask}, {k}, {k}", f"ADD {k}, {src}, {q}", f"SUBS $1, {t}, {t}", f"MOVB {w}, ({q})", "BNE mark")
note("Move the other symbols up, eight positions at a time; the product has the number of marks up to every byte.")
marks = T[2]
a(f"MOVD {src}, {marks}", f"MOVD {b[0]}, {src}", f"MOVD ${FULL}(RSP), {b[0]}", f"MOVD {b[0]}, {dst}", f"ADD {size}, {dst}, {dst2}", f"MOVD {dst2}, {end}", f"MOVD $0x0101010101010101, {ones}", f"MOVD $0x0706050403020100, {w}", f"FMOVD {w}, F6",
  "move:", f"MOVD.P 8({marks}), {w}", f"FMOVQ.P 8({src}), F4", f"MUL {ones}, {w}, {w}", f"FMOVD {w}, F5", f"LSR $56, {w}, {w}", "VSUB V5.B8, V6.B8, V5.B8", f"SUB {w}, {src}, {src}", "VTBL V5.B8, [V4.B16], V5.B8", f"FMOVD.P F5, 8({dst})", f"FMOVD.P F5, 8({dst2})", f"CMP {end}, {dst}", "BNE move")
note("The first symbol with -1 has the highest state.")
a(f"MOVD ZR, {k}", "lows:", f"SUB {x}, {k}, {k}", f"MOVBU.P 1({lo0}), {w}", f"AND {mask}, {k}, {k}", f"ADD {k}, {b[0]}, {q}", f"ADD {size}, {q}, {t}", f"SUBS $1, {m}, {m}", f"MOVB {w}, ({q})", f"MOVB {w}, ({t})", "BNE lows", "B fill")

note("More than 48 positions")
a("long:", f"ADD $48, {lay}, {T[0]}", "long1:", f"FMOVQ.P F0, 16({T[0]})", f"CMP {k}, {T[0]}", "BLO long1")
if not EXT:  # the running entry was in T[0]
    a(f"LSL $8, {i}, {T[0]}", f"SUB {sizef}, {T[0]}, {T[0]}", f"ADD $256, {T[0]}, {T[0]}")
a("B laid")

official = open("upstream/buildDtable_asm_arm64.s").read()
note("The official code")
a("slow:")
out += re.split(r"TEXT [^\n]*\n", official, maxsplit=1)[1].rstrip().split("\n")
print("// Code generated by csrc/gen.py. DO NOT EDIT.\n// The slow path is the code of klauspost/compress/zstd (BSD-3-Clause, see LICENSE).\n")
print("\n".join(out))
