#!/usr/bin/env python3
"""Generator of the huff0 decoding loops for Kunpeng 920B: gen.py <function> <4x|1x> <main|8b|4b> [inner]

Every stream keeps its next bits at the top of V, the number of bits used up in the low six bits of Q and the
address of its eight byte window in P. Three loops share the work:

  one     the iterations of the official code with one lookup per symbol in the caller's table. The refill is
          merged into V beside a lookup, so no load is on the critical path.
  pair    the same iterations for codes of up to four bits: every lookup in a small table gives two symbols.
  two     one or two symbols per lookup in a table built on the stack. With four streams it runs in passes,
          because the streams advance at different speeds: a pass cannot go beyond an iteration that the official
          code would do, and a stream that is near this point is parked on a table entry of zero length. The
          last symbols are decoded by "one".
"""
import sys

name, streams, kind, *opts = sys.argv[1:]
S = {"4x": 4, "1x": 1}[streams]
NSYM, ROOM, MAXLOG = {"main": (5, 8, 11), "8b": (7, 8, 8), "4b": (14, 16, 4)}[kind]
INNER = "inner" in opts  # this context keeps the input pointers and has a field "inner"
B = 8 if kind == "4b" else 11  # index bits of the table for two symbols
XMIN = B - MAXLOG              # the caller's index is at least this much shorter
MIN = {"4x": 200, "1x": 250}[streams]  # shortest stream for which this table is built
STREAMS = range(S)
R = [f"R{i}" for i in range(31)]
V, Q, P, O = R[0:4], R[4:8], R[8:12], R[12:16]
TBL, SH, CNT = R[16], R[17], R[19]
X = R[20:27] + [R[30]]
F = [f"F{i}" for i in range(32)]
W = [f"V{i}" for i in range(32)]
CTX = {"4x": dict(pbr=0, peek=8, out=16, every=24, tbl=32, decoded=40, limit=48, low=56, ip=64, inner=96), "1x": dict(pbr=0, peek=8, out=16, cap=24, tbl=32, decoded=40, low=48, ip=56)}[streams]
out = []


def a(*lines):
    for l in lines:
        out.append(l if not l or l.endswith(":") or l[0] in "#T\t/" else "\t" + l)


def c(text):
    a("", "\t// " + text)


# Stack: scalars, then the tables of two-symbol entries.
s_out, s_every, s_limit, s_low, s_rec, s_top, s_zero, s_tbl = (f"{8 * i}(RSP)" for i in range(1, 9))
TE = 80                            # bits | symbols<<6
TS = TE + (1 << B) + 16            # the symbols
SE = TS + (2 << B) + 32            # what can follow the current first code: entries ...
SS = SE + (1 << B - 1) + 16        # ... and symbols
FRAME = ((TS + (2 << B) if kind == "4b" else SS + (1 << B - 1)) + 16) // 16 * 16 + 8


def entry():
    ctx, br, every, limit, low, t = X[0:6]
    a('#include "textflag.h"', "", f"// func {name}(ctx *decompress{streams}Context)", f"TEXT ·{name}(SB), ${FRAME}-8")
    a(f"MOVD ctx+0(FP), {ctx}", f"MOVD {CTX['pbr']}({ctx}), {br}", f"MOVBU {CTX['peek']}({ctx}), {SH}", f"MOVD {CTX['out']}({ctx}), {O[0]}", f"MOVD {CTX['tbl']}({ctx}), {TBL}", f"MOVD {CTX['low']}({ctx}), {low}")
    for s in STREAMS:
        a(f"MOVD {CTX['ip'] + 8 * s}({ctx}), {P[s]}", f"MOVD {32 + 48 * s}({br}), {V[s]}", f"MOVBU {40 + 48 * s}({br}), {Q[s]}")
    if S == 4:
        a(f"MOVD {CTX['every']}({ctx}), {every}", f"MOVD {CTX['limit']}({ctx}), {limit}")
        a(f"ADD {every}, {O[0]}, {O[1]}", f"ADD {every}<<1, {O[0]}, {O[2]}", f"ADD {every}<<1, {O[1]}, {O[3]}")
    else:
        a(f"MOVD {CTX['cap']}({ctx}), {every}", f"ADD {O[0]}, {every}, {limit}")
    a(f"STP ({O[0]}, {every}), {s_out}", f"STP ({limit}, {low}), {s_limit}")
    c("Nothing to do if the first iteration does not fit.")
    a(f"SUB {O[0]}, {limit}, {t}", f"SUBS ${ROOM}, {t}, {t}", "BLT none", f"ADD $8, {low}, {ctx}")
    for s in STREAMS:
        a(f"CMP {ctx}, {P[s]}", "BLO none")


def lookup1(s, e, i=X[4]):
    """next symbol of stream s: e = symbol<<8 | length"""
    a(f"LSR {SH}, {V[s]}, {i}", f"MOVHU ({TBL})({i}<<1), {e}")


def merge(s, D, T):
    """Fill V with the bits in front of the window. V stays valid for the lookup that is under way."""
    a(f"MOVD -8({P[s]}), {D}", f"NEG {Q[s]}, {T}", f"LSR {T}, {D}, {D}", f"ORR {D}, {V[s]}, {V[s]}")


def bytes_done(s, T, keep="$7"):
    a(f"UBFX $3, {Q[s]}, $3, {T}", f"SUB {T}, {P[s]}, {P[s]}", f"AND {keep}, {Q[s]}, {Q[s]}")


def refill():
    for s in STREAMS:
        bytes_done(s, X[0])
        a(f"MOVD ({P[s]}), {V[s]}", f"LSL {Q[s]}, {V[s]}, {V[s]}")


def exact():
    """Iterations of NSYM symbols until the output or the input runs out, as in the official code."""
    E, D, bound, I, T = X[5], X[6], X[7], X[4], X[0]
    a("one:", f"MOVD {s_limit}, {X[0]}", f"MOVD {s_low}, {X[1]}", f"SUB {O[0]}, {X[0]}, {X[0]}", f"SUBS ${ROOM}, {X[0]}, {X[0]}", "BLT done",
      f"MOVD ${NSYM}, {CNT}", f"UDIV {CNT}, {X[0]}, {CNT}", f"ADD $1, {CNT}, {CNT}")
    if S > 1:
        c("A refill moves a window by at most seven bytes. Stream 0 is the lowest one: the loop tests it.")
        for s in STREAMS[1:]:
            a(f"SUB {X[1]}, {P[s]}, {X[2]}", f"LSR $3, {X[2]}, {X[2]}", f"CMP {CNT}, {X[2]}", f"CSEL LO, {X[2]}, {CNT}, {CNT}")
        a(f"CBZ {CNT}, done")
    a(f"ADD $8, {X[1]}, {bound}", f"CMP {bound}, {P[0]}", "BLO done")
    if kind == "4b":
        te = X[1]
        a(f"MOVD ${TE}(RSP), {te}", f"MOVD ${TS}(RSP), {TBL}", "PCALIGN $64", "loop1:")
        for k in range(0, NSYM, 2):
            for s in STREAMS:
                a(f"LSR ${64 - B}, {V[s]}, {I}", f"MOVBU ({te})({I}), {E}", f"MOVHU ({TBL})({I}<<1), {D}", f"MOVH {D}, {k}({O[s]})")
                if k == NSYM - 2:
                    merge(s, D, T)
                    bytes_done(s, T)
                    a(f"ADD ${NSYM}, {O[s]}, {O[s]}")
                a(f"LSL {E}, {V[s]}, {V[s]}", f"ADD {E}, {Q[s]}, {Q[s]}")
    else:
        a("PCALIGN $64", "loop1:")
        for k in range(0, NSYM - 1, 2):
            for s in STREAMS:
                lookup1(s, X[s])
                if k == 2 and NSYM * MAXLOG + MAXLOG > 64:
                    merge(s, E, D)
                a(f"LSL {X[s]}, {V[s]}, {V[s]}", f"ADD {X[s]}, {Q[s]}, {Q[s]}")
            for s in STREAMS:
                lookup1(s, E)
                a(f"LSL {E}, {V[s]}, {V[s]}", f"ADD {E}, {Q[s]}, {Q[s]}", f"BFXIL $8, {X[s]}, $8, {E}", f"MOVH {E}, {k}({O[s]})")
        for s in STREAMS:
            lookup1(s, E)
            merge(s, D, T)
            bytes_done(s, T)
            a(f"LSL {E}, {V[s]}, {V[s]}", f"ADD {E}, {Q[s]}, {Q[s]}", f"LSR $8, {E}, {E}", f"MOVB {E}, {NSYM - 1}({O[s]})", f"ADD ${NSYM}, {O[s]}, {O[s]}")
    a(f"UBFX $3, {Q[0]}, $3, {T}", f"SUB {T}, {P[0]}, {T}", f"SUBS $1, {CNT}, {CNT}", f"CCMP NE, {T}, {bound}, $0", "BHS loop1")
    refill()
    a("B one")


def ret():
    a("MOVD (RSP), R30 // saved by the prologue", "RET")


def leave():
    ctx, br, T, Y = X[0:4]
    a("done:", f"MOVD ctx+0(FP), {ctx}", f"MOVD {CTX['pbr']}({ctx}), {br}")
    if S == 4:
        c("Hand the state back: off = ip - in, value = the window above a marker bit.")
        for s in STREAMS:
            a(f"MOVD ({P[s]}), {Y}", f"MOVD {48 * s}({br}), {T}", f"ORR $1, {Y}, {Y}", f"SUB {T}, {P[s]}, {T}", f"LSL {Q[s]}, {Y}, {Y}", f"STP ({T}, {Y}), {24 + 48 * s}({br})")
            if INNER:
                a(f"MOVD {P[s]}, {CTX['ip'] + 8 * s}({ctx})")
        a(f"MOVD {s_out}, {T}")
        if INNER:
            a(f"MOVD {O[0]}, {CTX['inner']}({ctx})")
        a(f"SUB {T}, {O[0]}, {T}", f"LSL $2, {T}, {T}", f"MOVD {T}, {CTX['decoded']}({ctx})")
        ret()
        c("No iteration at all")
        a("none:", f"MOVD ctx+0(FP), {ctx}", f"MOVD {CTX['pbr']}({ctx}), {br}", f"MOVD $1, {CNT}")
        for s in STREAMS:
            a(f"MOVD {48 * s}({br}), {T}", f"LSL {Q[s]}, {CNT}, {Y}", f"SUB {T}, {P[s]}, {T}", f"ORR {V[s]}, {Y}, {Y}", f"STP ({T}, {Y}), {24 + 48 * s}({br})")
        a(f"MOVD ZR, {CTX['decoded']}({ctx})")
        ret()
    else:
        c("Hand the state back: off = ip - in, value = the window without the bits used up, bitsRead.")
        a(f"MOVD ({P[0]}), {V[0]}", f"LSL {Q[0]}, {V[0]}, {V[0]}")
        a("none1:", f"MOVD ({br}), {T}", f"SUB {T}, {P[0]}, {T}", f"STP ({T}, {V[0]}), 24({br})", f"MOVB {Q[0]}, 40({br})", f"MOVD {CTX['out']}({ctx}), {T}", f"SUB {T}, {O[0]}, {T}", f"MOVD {T}, {CTX['decoded']}({ctx})")
        ret()
        a("none:", f"MOVD ctx+0(FP), {ctx}", f"MOVD {CTX['pbr']}({ctx}), {br}", "B none1")


# ---------------------------------------------------------------- codes of up to four bits: two symbols per lookup

def pairs():
    """All 256 indexes at once with table lookups: symbol i>>(8-log), then symbol (i<<n1)>>(8-log)."""
    T, te, ts, log = X[0:4]
    idx, step, right, n, sy, i1, n1, s1, s2, n2 = (W[i] for i in range(10))
    c("The caller's table has at most 16 entries: collect the lengths and the symbols.")
    a(f"MOVD $64, {log}", f"SUB {SH}, {log}, {log}", f"MOVD $2, {CNT}", f"LSL {log}, {CNT}, {CNT}", f"ADD {CNT}, {TBL}, {T}", f"MOVD ${TE}(RSP), {te}", f"VEOR {n}.B16, {n}.B16, {n}.B16", f"VEOR {sy}.B16, {sy}.B16, {sy}.B16")
    a("entry4:", f"VEXT $15, {n}.B16, {n}.B16, {n}.B16", f"VEXT $15, {sy}.B16, {sy}.B16, {sy}.B16", f"SUB $2, {T}, {T}", f"VLD1 ({T}), {n}.B[0]", f"ADD $1, {T}, {ts}", f"VLD1 ({ts}), {sy}.B[0]", f"SUBS $2, {CNT}, {CNT}", "BNE entry4")
    c("All 256 indexes i: the first symbol is entry i>>(8-log), the second one entry (i<<n1)>>(8-log).")
    a(f"MOVD $0x0706050403020100, {T}", f"VMOV {T}, {idx}.D[0]", f"MOVD $0x0f0e0d0c0b0a0908, {T}", f"VMOV {T}, {idx}.D[1]", f"VMOVI $16, {step}.B16", f"SUB $8, {log}, {T}", f"VDUP {T}, {right}.B16", f"MOVD ${TS}(RSP), {ts}", f"MOVD $16, {CNT}")
    a("pairs:", f"USHL({right}, {idx}, {i1})", f"VTBL {i1}.B16, [{sy}.B16], {s1}.B16", f"VTBL {i1}.B16, [{n}.B16], {n1}.B16", f"USHL({n1}, {idx}, {i1})", f"USHL({right}, {i1}, {i1})", f"VTBL {i1}.B16, [{sy}.B16], {s2}.B16", f"VTBL {i1}.B16, [{n}.B16], {n2}.B16",
      f"VADD {step}.B16, {idx}.B16, {idx}.B16", f"VADD {n1}.B16, {n2}.B16, {n2}.B16", f"VZIP1 {s2}.B16, {s1}.B16, {i1}.B16", f"VZIP2 {s2}.B16, {s1}.B16, {s1}.B16",
      f"FMOVQ.P F{n2[1:]}, 16({te})", f"FMOVQ F{i1[1:]}, ({ts})", f"FMOVQ F{s1[1:]}, 16({ts})", f"ADD $32, {ts}, {ts}", f"SUBS $1, {CNT}, {CNT}", "BNE pairs")


def encode_ushl():
    for i, l in enumerate(out):
        if l.startswith("\tUSHL("):
            m, n_, d = (int(r.strip()[1:]) for r in l[6:-1].split(","))
            out[i] = f"\tWORD $0x{0x6E204400 | m << 16 | n_ << 5 | d:08x} // ushl v{d}.16b, v{n_}.16b, v{m}.16b"


# ---------------------------------------------------------------- two symbols per lookup

def choose():
    """X[5] = limit - out - ROOM, X[4] = ilowest"""
    c("Short streams do not pay for the table.")
    a(f"CMP ${MIN}, {X[5]}", "BLT one")
    if S == 1:
        a(f"SUB {X[4]}, {P[0]}, {X[1]}", f"CMP ${MIN // 2}, {X[1]}", "BLT one")
    a(f"CMP $61, {SH}", "BHI one")


def build():
    """Tables for two symbols: walk through the first symbols from the shortest code to the longest."""
    pos, n1, r, run, te, ts, se, x = CNT, *X[0:7]
    T, U, st, cnt = O
    t = [X[7], Q[0], Q[1], Q[2]]
    lim = X[7]
    far = SS - SE
    c(f"The shortest code is the last one. n1: length of the first symbol, r = {B}-n1: index bits left for the second one.")
    a(f"// The caller's index has x bits less than {B}.")
    a(f"SUB ${64 - B}, {SH}, {x}", f"MOVD ${1 << B}, {pos}", f"LSR {x}, {pos}, {cnt}", f"ADD {cnt}<<1, {TBL}, {T}", f"MOVBU -2({T}), {n1}", f"MOVD ${B}, {r}", f"SUB {n1}, {r}, {r}", f"CMP {n1}, {r}", "BLT one2")
    a(f"MOVD ${TE}(RSP), {te}", f"MOVD ${TS}(RSP), {ts}", f"MOVD ${SE}(RSP), {se}")
    c("The caller's table with r index bits: every 2^(n1-x)-th entry, or all entries 2^(x-n1) times")
    a(f"MOVD {TBL}, {T}", f"SUBS {x}, {n1}, {st}", "BEQ follow", "BHI gather", f"NEG {st}, {st}")
    a("double:", f"MOVD {cnt}, {U}", f"LSL $1, {cnt}, {cnt}", "double1:", f"SUBS $8, {U}, {U}", f"ADD {U}<<1, {T}, {run}", f"FMOVQ ({run}), {F[0]}", f"ADD {U}<<2, {ts}, {run}",
      f"VZIP1 {W[0]}.H8, {W[0]}.H8, {W[1]}.H8", f"VZIP2 {W[0]}.H8, {W[0]}.H8, {W[2]}.H8", f"FMOVQ {F[1]}, ({run})", f"FMOVQ {F[2]}, 16({run})", "BNE double1", f"MOVD {ts}, {T}", f"SUBS $1, {st}, {st}", "BNE double", "B follow")
    a("gather:", f"MOVD $1, {cnt}", f"LSL {st}, {cnt}, {st}", f"LSL {r}, {cnt}, {cnt}", f"MOVD {ts}, {U}")
    for s in range(1, 4):
        a(f"FMOVD {t[s]}, {F[24 + s]}")
    a("PCALIGN $32", "gather1:")
    a(f"MOVHU ({T}), {t[0]}", f"MOVHU ({T})({st}<<1), {t[1]}", f"ADD {st}<<2, {T}, {T}", f"MOVHU ({T}), {t[2]}", f"MOVHU ({T})({st}<<1), {t[3]}", f"ADD {st}<<2, {T}, {T}")
    a(f"BFI $16, {t[1]}, $16, {t[0]}", f"BFI $16, {t[3]}, $16, {t[2]}", f"BFI $32, {t[2]}, $32, {t[0]}", f"MOVD.P {t[0]}, 8({U})", f"SUBS $4, {cnt}, {cnt}", "BNE gather1", f"MOVD {ts}, {T}")
    for s in range(1, 4):
        a(f"FMOVD {F[24 + s]}, {t[s]}")
    c("Entries: 64+n1 for the first symbol, and 64+n2 for the second one if both codes fit")
    one64, fit, base, both, inc = W[16], W[17], W[18], W[19], W[20]
    a("follow:", f"VMOVI $64, {one64}.B16", f"VDUP {r}, {fit}.B16", f"ADD $64, {n1}, {cnt}", f"VDUP {cnt}, {base}.B16", f"VMOVI ${128 + B}, {both}.B16", f"VMOVI $1, {inc}.B16")
    a(f"MOVD $1, {cnt}", f"LSL {r}, {cnt}, {cnt}", f"MOVD {se}, {U}")
    a("follow1:", f"FLDPQ ({T}), ({F[0]}, {F[1]})", f"ADD $32, {T}, {T}", f"VUZP1 {W[1]}.B16, {W[0]}.B16, {W[2]}.B16", f"VUZP2 {W[1]}.B16, {W[0]}.B16, {W[3]}.B16")
    a(f"VUMIN {fit}.B16, {W[2]}.B16, {W[4]}.B16", f"VCMEQ {W[2]}.B16, {W[4]}.B16, {W[4]}.B16", f"VADD {one64}.B16, {W[2]}.B16, {W[2]}.B16", f"VAND {W[4]}.B16, {W[2]}.B16, {W[2]}.B16", f"VADD {base}.B16, {W[2]}.B16, {W[2]}.B16",
      f"FMOVQ {F[3]}, {far}({U})", f"FMOVQ.P {F[2]}, 16({U})", f"SUBS $16, {cnt}, {cnt}", "BHI follow1")
    if XMIN == 0:
        c("Below lim index bits no second code fits. If x is 0 a faster loop converts the rest of the table.")
        a(f"MOVD $1, {lim}", f"CMP $0, {x}", f"CSEL EQ, {n1}, {lim}, {lim}")

    c("All first symbols with n1 bits; pos entries are still missing")
    a("level:", f"MOVD $1, {run}", f"LSL {r}, {run}, {run}", f"FMOVQ ({se}), {F[2]}", f"FMOVQ {far}({se}), {F[3]}", f"CMP $3, {r}", "BLS short" if XMIN < 3 else "BEQ short3")

    def first(width):
        """the next first symbol, or on to the next length"""
        a(f"LSR {x}, {pos}, {T}", f"ADD {T}<<1, {TBL}, {T}", f"MOVBU -2({T}), {U}", f"CMP {n1}, {U}", "BNE next", f"SUB {width}, {pos}, {pos}", f"SUB $1, {T}, {T}", f"VLD1R ({T}), [{W[5]}.B16]")

    a("symbol:")
    first(run)
    a(f"MOVD {run}, {cnt}", f"ADD {te}, {pos}, {T}", f"ADD {pos}<<1, {ts}, {U}", f"MOVD {se}, {st}")
    a("copy:", f"FMOVQ {far}({st}), {F[3]}", f"FMOVQ.P 16({st}), {F[2]}", f"VZIP1 {W[3]}.B16, {W[5]}.B16, {W[6]}.B16", f"VZIP2 {W[3]}.B16, {W[5]}.B16, {W[7]}.B16",
      f"FMOVQ.P {F[2]}, 16({T})", f"FMOVQ {F[6]}, ({U})", f"FMOVQ {F[7]}, 16({U})", f"ADD $32, {U}, {U}", f"SUBS $16, {cnt}, {cnt}", "BNE copy")
    a(f"CBNZ {pos}, symbol", "B built")
    if XMIN < 3:
        a("short:", f"CMP $2, {r}", "BEQ short2", "BLO short1")
    for l, width, ste, sts in (("short3", 8, f"FMOVD {F[2]}, ({T})", "FMOVQ"), ("short2", 4, f"FMOVS {F[2]}, ({T})", "FMOVD"), ("short1", 2, f"MOVH {st}, ({T})", "FMOVS"))[:3 if XMIN < 3 else 1]:
        a(f"{l}:")
        if width == 2:
            a(f"VMOV {W[2]}.H[0], {st}", "short1a:")
            l = "short1a"
        first(f"${width}")
        a(f"ADD {te}, {pos}, {T}", f"ADD {pos}<<1, {ts}, {U}", f"VZIP1 {W[3]}.B16, {W[5]}.B16, {W[6]}.B16", ste, f"{sts} {F[6]}, ({U})", f"CBNZ {pos}, {l}", "B built")
    c("The next longer first code: every second entry is left, and one bit less for the second symbol")
    a("next:", f"ADD $1, {n1}, {n1}", f"SUB $1, {r}, {r}", *([f"CMP {lim}, {r}", "BLT singles"] if XMIN == 0 else []), f"VADD {inc}.B16, {base}.B16, {base}.B16", f"MOVD $1, {cnt}", f"LSL {r}, {cnt}, {cnt}", f"MOVD {se}, {T}", f"MOVD {se}, {U}")
    a("halve:", f"FLDPQ {far}({T}), ({F[2]}, {F[3]})", f"FLDPQ.P 32({T}), ({F[0]}, {F[1]})", f"VUZP1 {W[1]}.B16, {W[0]}.B16, {W[0]}.B16", f"VUZP1 {W[3]}.B16, {W[2]}.B16, {W[2]}.B16")
    a(f"VCMEQ {both}.B16, {W[0]}.B16, {W[4]}.B16", f"VADD {inc}.B16, {W[0]}.B16, {W[0]}.B16", f"VBIT {W[4]}.B16, {base}.B16, {W[0]}.B16", f"FMOVQ {F[2]}, {far}({U})", f"FMOVQ.P {F[0]}, 16({U})", f"SUBS $16, {cnt}, {cnt}", "BHI halve", "B level")
    if XMIN > 0:
        a("built:")
        return
    c("The other codes are too long for a second symbol, and x is 0.")
    a("singles:", f"MOVD {TBL}, {T}", f"MOVD {te}, {U}", f"MOVD {ts}, {st}", f"SUBS $16, {pos}, {pos}", "BLO few")
    a("single:", f"FLDPQ ({T}), ({F[0]}, {F[1]})", f"VUZP1 {W[1]}.B16, {W[0]}.B16, {W[2]}.B16", f"VUSHR $8, {W[0]}.H8, {W[0]}.H8", f"VUSHR $8, {W[1]}.H8, {W[1]}.H8", f"VADD {one64}.B16, {W[2]}.B16, {W[2]}.B16",
      f"FMOVQ {F[2]}, ({U})", f"FMOVQ {F[0]}, ({st})", f"FMOVQ {F[1]}, 16({st})", f"ADD $32, {T}, {T}", f"ADD $16, {U}, {U}", f"ADD $32, {st}, {st}", f"SUBS $16, {pos}, {pos}", "BHS single")
    a(f"CMN $16, {pos}", "BEQ built", f"ADD {pos}<<1, {T}, {T}", f"ADD {pos}, {U}, {U}", f"ADD {pos}<<1, {st}, {st}", f"MOVD ZR, {pos}", "B single")
    a("few:", f"ADD $16, {pos}, {pos}", "few1:", f"SUB $1, {pos}, {pos}", f"MOVHU ({TBL})({pos}<<1), {T}", f"ADD $64, {T}, {U}", f"LSR $8, {T}, {T}", f"MOVB {U}, ({te})({pos})", f"MOVH {T}, ({ts})({pos}<<1)", f"CBNZ {pos}, few1")
    a("built:")


def lookup2(s, k, last, TEs):
    """one lookup of stream s; at the last one the window is loaded again"""
    E, SY, T, D, I = X[0:5]
    if last:
        bytes_done(s, T, "$~0x38")
        a(f"MOVD ({P[s]}), {D}")
    a(f"LSR ${64 - B}, {V[s]}, {I}", f"MOVBU ({TEs})({I}), {E}", f"MOVHU ({TBL})({I}<<1), {SY}", f"LSR $6, {Q[s]}, {T}")
    a(*([f"ADD {E}, {Q[s]}, {Q[s]}", f"LSL {Q[s]}, {D}, {V[s]}"] if last else [f"LSL {E}, {V[s]}, {V[s]}", f"ADD {E}, {Q[s]}, {Q[s]}"]), f"MOVH {SY}, ({T})")


def two4():
    """Four streams. Q[s] = address of the next output byte << 6 | bits used up"""
    ZE = O  # address of the entries, for every stream
    k = 35  # a bound below 2^30 is divided by NSYM with a multiplication
    c("Two symbols per lookup. top = the last start of an iteration that the output allows, rec = 2^32 / table log")
    a(f"MOVD {s_limit}, {X[2]}", f"MOVD {s_out}, {X[0]}", f"MOVD {s_every}, {X[1]}", f"SUB {X[0]}, {X[2]}, {X[5]}", f"SUB ${ROOM}, {X[5]}, {X[5]}")
    a(f"MOVD ${NSYM}, {X[2]}", f"UDIV {X[2]}, {X[5]}, {X[3]}", f"MUL {X[2]}, {X[3]}, {X[3]}", f"MOVD $64, {X[4]}", f"SUB {SH}, {X[4]}, {X[4]}", f"MOVD $1<<32, {X[5]}", f"UDIV {X[4]}, {X[5]}, {X[5]}", f"STP ({X[5]}, {X[3]}), {s_rec}", f"STP (ZR, {TBL}), {s_zero}")
    for s in STREAMS:
        a(f"ADD {X[0]}<<6, {Q[s]}, {Q[s]}", f"ADD {X[1]}, {X[0]}, {X[0]}")
    a(f"MOVD ${TS}(RSP), {TBL}")
    c("How many symbols can every stream decode so that the official code would still start an iteration there?")
    low, rec, top, t, u, o, ev = X[0], X[1], CNT, X[2], X[3], X[4], X[5]
    a("pass:", f"MOVD {s_low}, {low}", f"MOVD {s_rec}, {rec}", f"MOVD {s_top}, {top}", f"MOVD {s_out}, {o}", f"MOVD {s_every}, {ev}")
    for s in STREAMS:
        a(f"SUB {low}, {P[s]}, {t}", f"LSL $3, {t}, {t}", f"AND $63, {Q[s]}, {u}", f"SUB {u}, {t}, {t}", f"SUB $57, {t}, {t}", f"MUL {rec}, {t}, {t}", f"LSR $6, {Q[s]}, {O[s]}", f"SUB {o}, {O[s]}, {O[s]}")
        if s + 1 < S:
            a(f"ADD {ev}, {o}, {o}")
        a(f"LSR $32, {t}, {t}", f"ADD {O[s]}, {t}, {t}", f"CMP {top}, {t}", f"CSEL LO, {t}, {top}, {top}")
    a(f"MOVD ${(2**k + NSYM - 1) // NSYM}, {t}", f"MUL {t}, {top}, {top}", f"LSR ${k}, {top}, {top}")
    a(*{5: [f"ADD {top}<<2, {top}, {top}"], 7: [f"LSL $3, {top}, {t}", f"SUB {top}, {t}, {top}"]}[NSYM])
    c("Stop when no stream has 32 symbols left. Park the streams with less than 16; the shortest of the others sets the number of iterations.")
    te, zero, m = X[0], X[1], X[4]
    a(f"SUB {O[0]}, {top}, {O[0]}")
    for s in STREAMS[1:]:
        a(f"SUB {O[s]}, {top}, {O[s]}", f"CMP {O[s - 1] if s == 1 else m}, {O[s]}", f"CSEL HI, {O[s]}, {O[s - 1] if s == 1 else m}, {m}")
    a(f"CMP $32, {m}", "BLO finish", f"MOVD ${TE}(RSP), {te}", f"MOVD ${s_zero}, {zero}", f"MOVD $-1, {CNT}")
    for s in STREAMS:
        a(f"LSR $3, {O[s]}, {t}", f"LSR ${64 - B}, {V[s]}, {u}", f"SUBS $2, {t}, {t}", f"SUB {u}, {zero}, {u}", f"CSEL HS, {te}, {u}, {O[s]}", f"CMP {CNT}, {t}", f"CSEL LO, {t}, {CNT}, {CNT}")
    a(f"ADD $2, {CNT}, {CNT}", "PCALIGN $64", "loop2:")
    for k in range(4):
        for s in STREAMS:
            lookup2(s, k, k == 3, ZE[s])
    a(f"SUB $1, {CNT}, {CNT}", f"CBNZ {CNT}, loop2", "B pass")

    c("Decode one by one up to position top. O[s]: symbols missing in stream s, m: their maximum.")
    left, E, I, T = X[0:4], X[5], X[6], X[7]
    a("finish:", f"ADD $3, {m}, {E}")
    for s in STREAMS:
        a(f"MOVD {O[s]}, {left[s]}")
    a(f"MOVD {s_tbl}, {TBL}", f"MOVD {s_out}, {O[0]}", f"MOVD {s_every}, {I}", f"ADD {top}, {O[0]}, {O[0]}")
    for s in STREAMS[1:]:
        a(f"ADD {I}, {O[s - 1]}, {O[s]}")
    a(f"LSR $2, {E}, {CNT}", f"CBZ {CNT}, ready", "last:")
    I = X[4]
    for s in STREAMS:
        bytes_done(s, T)
        a(f"MOVD ({P[s]}), {V[s]}", f"LSL {Q[s]}, {V[s]}, {V[s]}")
    for k in range(4):
        for s in STREAMS:
            lookup1(s, E, I)
            a(f"SUB {left[s]}, {O[s]}, {T}", f"SUBS $1, {left[s]}, {I}", f"CSEL GE, {I}, ZR, {left[s]}", f"CSEL GE, {E}, ZR, {E}", f"LSL {E}, {V[s]}, {V[s]}", f"ADD {E}, {Q[s]}, {Q[s]}", f"LSR $8, {E}, {E}", f"MOVB {E}, ({T})")
    a(f"SUB $1, {CNT}, {CNT}", f"CBNZ {CNT}, last", "ready:")
    refill()
    a("B one")


def two1():
    """One stream: the loop tests the limits and stops early enough to complete an iteration of the official code."""
    qmax, pmin, te, tbl = V[1], V[2], V[3], Q[1]
    E, SY, T, D, I = X[0:5]
    margin = (57 + 4 * B + (NSYM - 1) * MAXLOG + 18 + 7) // 8
    c("Two symbols per lookup. The loop leaves room for the rest of an iteration of the official code and one more.")
    a(f"MOVD {s_out}, {T}", f"MOVD {s_limit}, {qmax}", f"MOVD {s_low}, {pmin}", f"ADD {T}<<6, {Q[0]}, {Q[0]}", f"SUB ${8 + NSYM - 1 + ROOM}, {qmax}, {qmax}", f"LSL $6, {qmax}, {qmax}", f"ORR $63, {qmax}, {qmax}", f"ADD ${margin}, {pmin}, {pmin}",
      f"MOVD {TBL}, {tbl}", f"MOVD ${TE}(RSP), {te}", f"MOVD ${TS}(RSP), {TBL}", "PCALIGN $64", "loop2:")
    for k in range(4):
        a(f"LSR ${64 - B}, {V[0]}, {I}", f"MOVBU ({te})({I}), {E}", f"MOVHU ({TBL})({I}<<1), {SY}", f"LSR $6, {Q[0]}, {T}", f"MOVH {SY}, ({T})")
        if k == 3:
            merge(0, D, T)
            bytes_done(0, T, "$~0x38")
        a(f"LSL {E}, {V[0]}, {V[0]}", f"ADD {E}, {Q[0]}, {Q[0]}")
    a(f"CMP {qmax}, {Q[0]}", f"CCMP LS, {P[0]}, {pmin}, $0", "BHS loop2")
    c("Complete the iteration one by one.")
    n, left = X[5], X[6]
    a(f"MOVD {tbl}, {TBL}", f"MOVD {s_out}, {T}", f"LSR $6, {Q[0]}, {O[0]}", f"SUB {T}, {O[0]}, {n}", f"ADD ${NSYM - 1}, {n}, {left}", f"MOVD ${NSYM}, {D}", f"UDIV {D}, {left}, {left}", f"MUL {D}, {left}, {left}", f"SUBS {n}, {left}, {left}")
    bytes_done(0, T)
    a(f"MOVD ({P[0]}), {V[0]}", f"LSL {Q[0]}, {V[0]}, {V[0]}", "BEQ ready", "last:")
    lookup1(0, E, I)
    a(f"LSL {E}, {V[0]}, {V[0]}", f"ADD {E}, {Q[0]}, {Q[0]}", f"LSR $8, {E}, {E}", f"MOVB.P {E}, 1({O[0]})", f"SUBS $1, {left}, {left}", "BNE last", "ready:")
    refill()
    a("B one")


entry()
if kind == "4b":
    pairs()
else:
    choose()
    build()
    two4() if S == 4 else two1()
    c("No two codes fit into an index: restore the output pointers.")
    a("one2:", f"MOVD {s_out}, {O[0]}")
    if S == 4:
        a(f"MOVD {s_every}, {X[0]}")
        for s in STREAMS[1:]:
            a(f"ADD {X[0]}, {O[s - 1]}, {O[s]}")
c("The iterations of the official code")
exact()
leave()
encode_ushl()
print("// Code generated by csrc/gen.py. DO NOT EDIT.\n")
print("\n".join(out))
