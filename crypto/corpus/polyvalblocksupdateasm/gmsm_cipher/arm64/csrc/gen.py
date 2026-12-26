#!/usr/bin/env python3
# Copyright 2018 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
#
# Written for this port (Kunpeng 920B). The table layout and the representation of
# the GHASH accumulator are those of Go's gcm_arm64.s.
"""Generates gcmAesEnc or gcmAesDec for arm64.

    gen.py enc|dec golang|ehoney [variant options]

Eight counter blocks per iteration. Their AES rounds are interleaved with the GHASH of
eight ciphertext blocks (Dec: the blocks of this iteration, Enc: those of the previous
one). On the 920B the fused AESE+AESMC pairs (two per cycle), PMULL (one per cycle) and
EOR3 compete for the same two vector pipes, plain vector operations use all four: so the
loop avoids EOR3 and keeps every AESE next to its AESMC. GHASH uses
the powers H^8..H^1 of the table with one reduction per eight blocks; the middle
Karatsuba products of two blocks share one TRN1/TRN2/EOR. Messages shorter than 128
bytes and the rest after the main loop use one aggregated reduction for up to eight
blocks; the partial last block is read and written with SVE predicates.
ehoney: the old Go version, which stores the whole last block (zero-padded) for Enc.
"""
import re
import sys

FN, FLAVOR = sys.argv[1], sys.argv[2]
ENC = FN == "enc"
DATA = FN == "data"   # gcmAesData: GHASH only
NAME = "gcmAesEnc" if ENC else "gcmAesDec"
# vector registers
B = list(range(8))            # counter blocks, AES states
KR = list(range(8, 18))       # round keys 0..9
KLAST, CTR, INC, POLY, ACC0, ACC1, ACCM = 18, 19, 20, 21, 22, 23, 24
OPT = {}
VARIANTS = []
for a in sys.argv[3:]:
    if a.startswith("+"):  # +name:opt=v,opt=v  -- an extra function for measurements
        n, _, o = a[1:].partition(":")
        VARIANTS.append((n, dict(x.split("=", 1) for x in o.split(",") if x)))
    else:
        k, v = a.split("=", 1)
        OPT[k] = v


def configure(opt):
    global EOR3_ACC, EOR3_RED, EOR3_FIN, GH_START, GH_END, SUFFIX, NOGHASH, NOAES
    # EOR3 runs on the two pipes that also do AES and PMULL: off by default
    EOR3_ACC = opt.get("eor3acc", "0") == "1"   # accumulate two products with one EOR3
    EOR3_RED = opt.get("eor3red", "0") == "1"   # EOR3 in the reduction
    EOR3_FIN = opt.get("eor3fin", "0") == "1"   # keystream ^ last key ^ data with one EOR3
    GH_START = float(opt.get("ghstart", "0.1" if ENC else "0.0"))  # where the GHASH stream starts and ends in the AES stream
    GH_END = float(opt.get("ghend", "0.6"))
    SUFFIX = opt.get("suffix", "")
    NOGHASH = opt.get("noghash") == "1"          # measurements only
    NOAES = opt.get("noaes") == "1"
    global PAIR0_LAST, ACCR, TEMPS
    PAIR0_LAST = opt.get("pair0", "last") == "last"  # the pair that needs the last reduction
    if PAIR0_LAST:
        ACCR, TEMPS = 25, [26, 27, 28, 29, 30, 31]
    else:  # the reduced accumulator shares a register with ACCM
        ACCR, TEMPS = ACCM, [25, 26, 27, 28, 29, 30, 31]
    global MEMCONST
    MEMCONST = opt.get("memconst", "1") == "1"  # INC and POLY loaded when needed: two more temporaries
    global CTRMODE, REST_EOR3, ALIGN
    ALIGN = int(opt.get("align", "0"))  # PCALIGN before the loops
    REST_EOR3 = opt.get("resteor3", "1") == "1"  # EOR3 where latency counts: the rest and the last reduction
    CTRMODE = opt.get("ctr", "tree")
    if MEMCONST:
        TEMPS = [INC, POLY] + TEMPS


configure(OPT)

# general registers
PTBL, DST, SRC, LEN, TPTR, KS, NR = "R0", "R1", "R2", "R3", "R5", "R6", "R7"

out = []


def emit(*lines):
    for l in lines:
        out.append(l if l.endswith(":") or l.startswith(("//", "#", "TEXT ")) else "\t" + l)


def V(r):
    return f"V{r}"


def xor3(a, b, c, d, eor3):
    """d = a ^ b ^ c"""
    if eor3:
        return [f"VEOR3 {a}.B16, {b}.B16, {c}.B16, {d}.B16"]
    if d in (a, b, c):
        x, y = [o for o in (a, b, c) if o != d][:2] if [a, b, c].count(d) == 1 else (a, b)
        return [f"VEOR {x}.B16, {d}.B16, {d}.B16", f"VEOR {y}.B16, {d}.B16, {d}.B16"]
    return [f"VEOR {a}.B16, {b}.B16, {d}.B16", f"VEOR {c}.B16, {d}.B16, {d}.B16"]


# ---------------------------------------------------------------- streams

def aes_stream(nr, data_src, data_off, dst_off):
    """Counters, rounds, keystream ^ data -> dst for eight blocks."""
    s = []
    # counters: CTR holds the next counter with the 32-bit words byte-reversed
    if not MEMCONST or CTRMODE == "chain":
        inc = V(INC)
        if MEMCONST:
            inc = "V%inc"
            s.append("FMOVQ 16(R11), F%inc")
        s.append(f"VADD {inc}.S4, V{CTR}.S4, V{B[1]}.S4")
        s.append(f"VREV32 V{CTR}.B16, V{B[0]}.B16")
        for j in range(1, 8):
            nxt = V(B[j + 1]) if j < 7 else V(CTR)
            s.append(f"VADD {inc}.S4, V{B[j]}.S4, {nxt}.S4")
            s.append(f"VREV32 V{B[j]}.B16, V{B[j]}.B16")
    elif CTRMODE == "tree":  # +1, +2, +4 from gcmConst: two additions to the next counter
        c = lambda k: f"V%c{k}"
        s += ["FMOVQ 16(R11), F%c1", "FMOVQ 32(R11), F%c2", "FMOVQ 64(R11), F%c4"]
        s += [f"VADD {c(1)}.S4, V{CTR}.S4, V{B[1]}.S4",
              f"VADD {c(2)}.S4, V{CTR}.S4, V{B[2]}.S4",
              f"VADD {c(4)}.S4, V{CTR}.S4, V{B[4]}.S4",
              f"VREV32 V{CTR}.B16, V{B[0]}.B16",
              f"VADD {c(2)}.S4, V{B[1]}.S4, V{B[3]}.S4",
              f"VADD {c(4)}.S4, V{B[1]}.S4, V{B[5]}.S4",
              f"VADD {c(4)}.S4, V{B[2]}.S4, V{B[6]}.S4",
              f"VADD {c(4)}.S4, V{B[4]}.S4, V{CTR}.S4",
              f"VREV32 V{B[1]}.B16, V{B[1]}.B16",
              f"VREV32 V{B[2]}.B16, V{B[2]}.B16",
              f"VADD {c(4)}.S4, V{B[3]}.S4, V{B[7]}.S4",
              f"VREV32 V{B[4]}.B16, V{B[4]}.B16",
              f"VREV32 V{B[3]}.B16, V{B[3]}.B16",
              f"VREV32 V{B[5]}.B16, V{B[5]}.B16",
              f"VREV32 V{B[6]}.B16, V{B[6]}.B16",
              f"VREV32 V{B[7]}.B16, V{B[7]}.B16"]
    else:  # flat: +1..+8 from gcmConst, one addition each
        s.append(f"VREV32 V{CTR}.B16, V{B[0]}.B16")
        for j in range(1, 8):
            s += [f"FMOVQ {16 * j}(R11), F%c{j}", f"VADD V%c{j}.S4, V{CTR}.S4, V{B[j]}.S4",
                  f"VREV32 V{B[j]}.B16, V{B[j]}.B16"]
        s += ["FMOVQ 128(R11), F%c8", f"VADD V%c8.S4, V{CTR}.S4, V{CTR}.S4"]
    for r in range(nr):
        if r < 10:
            key = V(KR[r])
        else:
            key = f"V%k{r}"
            s.append(f"FMOVQ {16 * r}({KS}), F%k{r}")
        for j in range(8):  # AESE+AESMC stay adjacent, the core fuses them
            s.append(f"AESE {key}.B16, V{B[j]}.B16" + (f"\n\tAESMC V{B[j]}.B16, V{B[j]}.B16" if r < nr - 1 else ""))
    for j in range(8):
        s.append(f"FMOVQ {data_off + 16 * j}({data_src}), F%d{j}")
        s += xor3(V(KLAST), f"V%d{j}", V(B[j]), V(B[j]), EOR3_FIN)
        s.append(f"FMOVQ F{B[j]}, {dst_off + 16 * j}({DST})")
    return s


def reduction(eor3=None):
    """ACC0, ACC1, ACCM -> ACCR, the official reduction with a shorter critical path"""
    red = EOR3_RED if eor3 is None else eor3
    poly = "V%poly" if MEMCONST else V(POLY)
    s = ["FMOVQ (R11), F%poly"] if MEMCONST else []
    s += [f"VEXT $8, V{ACC1}.B16, V{ACC0}.B16, V%re.B16",   # (ACC0.hi, ACC1.lo)
          f"VEXT $8, V{ACC0}.B16, V{ACC1}.B16, V%rv.B16",   # (ACC1.hi, ACC0.lo)
          f"VPMULL V{ACC0}.D1, {poly}.D1, V%rp1.Q1"]
    s += xor3(f"V{ACC1}", f"V{ACC0}", "V%re", "V%re", red)
    s += xor3("V%rp1", f"V{ACCM}", "V%re", "V%re", red)
    s += [f"VPMULL V%re.D1, {poly}.D1, V%rp2.Q1",
          "VEXT $8, V%rp2.B16, V%rp2.B16, V%rp2.B16"]
    s += xor3("V%rv", "V%rp2", "V%re", V(ACCR), red)
    return s


def REV(x):
    """the internal form of a data block"""
    if FLAVOR == "polyval":
        return f"VEXT $8, {x}.B16, {x}.B16, {x}.B16"
    return f"VREV64 {x}.B16, {x}.B16"


def ghash_stream(src, off, eor3=None):
    """GHASH of the eight blocks at src+off, aggregated with H^8..H^1, into ACCR."""
    s = []
    first = True
    for p in ((1, 2, 3, 0) if PAIR0_LAST else (0, 1, 2, 3)):
        a, b = 2 * p, 2 * p + 1
        xa, xb, ha, hb = f"%xa{p}", f"%xb{p}", f"%ha{p}", f"%hb{p}"
        la, lb, ma, mb, ka, kb = f"%la{p}", f"%lb{p}", f"%ma{p}", f"%mb{p}", f"%ka{p}", f"%kb{p}"
        s += [f"FMOVQ {off + 16 * a}({src}), F{xa}", f"FMOVQ {off + 16 * b}({src}), F{xb}",
              REV(f"V{xa}"), REV(f"V{xb}")]
        if p == 0:
            s.append(f"VEOR V{ACCR}.B16, V{xa}.B16, V{xa}.B16")
        s += [f"VTRN1 V{xb}.D2, V{xa}.D2, V{ma}.D2", f"VTRN2 V{xb}.D2, V{xa}.D2, V{mb}.D2",
              f"VEOR V{mb}.B16, V{ma}.B16, V{ma}.B16",
              f"FMOVQ {32 * a}({PTBL}), F{ha}",
              f"VPMULL V{xa}.D1, V{ha}.D1, V{la}.Q1", f"VPMULL2 V{xa}.D2, V{ha}.D2, V{ha}.Q1",
              f"FMOVQ {32 * b}({PTBL}), F{hb}",
              f"VPMULL V{xb}.D1, V{hb}.D1, V{lb}.Q1", f"VPMULL2 V{xb}.D2, V{hb}.D2, V{hb}.Q1"]
        prods = [(ACC1, la, lb), (ACC0, ha, hb)]
        for acc, u, w in prods:
            if first:
                s.append(f"VEOR V{u}.B16, V{w}.B16, V{acc}.B16")
            else:
                s += xor3(V(acc), f"V{u}", f"V{w}", V(acc), EOR3_ACC)
        s += [f"FMOVQ {32 * a + 16}({PTBL}), F{ka}", f"FMOVQ {32 * b + 16}({PTBL}), F{kb}",
              f"VPMULL V{ma}.D1, V{ka}.D1, V{ka}.Q1", f"VPMULL2 V{ma}.D2, V{kb}.D2, V{kb}.Q1"]
        if first:
            s.append(f"VEOR V{ka}.B16, V{kb}.B16, V{ACCM}.B16")
        else:
            s += xor3(V(ACCM), f"V{ka}", f"V{kb}", V(ACCM), EOR3_ACC)
        first = False
    return s + reduction(eor3)


def merge(a, b, start, end):
    """b spread over the part [start, end] of a"""
    res, j = [], 0
    if not a:
        return list(b)
    for i, x in enumerate(a):
        res.append(x)
        pos = (i + 1) / len(a)
        while j < len(b) and start + (end - start) * (j + 1) / len(b) <= pos:
            res.append(b[j])
            j += 1
    return res + b[j:]


def allocate(code, pool):
    """Virtual registers %name -> free registers of the pool, in program order."""
    first, last = {}, {}
    for i, s in enumerate(code):
        for v in re.findall(r"%(\w+)", s):
            first.setdefault(v, i)
            last[v] = i
    free, reg, res = list(pool), {}, []
    for i, s in enumerate(code):
        names = list(dict.fromkeys(re.findall(r"%(\w+)", s)))
        for v in names:
            if first[v] == i:
                if not free:
                    sys.exit(f"gen.py: no free register for %{v} at: {s}")
                reg[v] = free.pop(0)
        res.append(re.sub(r"%(\w+)", lambda m: str(reg[m[1]]), s))
        for v in names:
            if last[v] == i:
                free.append(reg[v])
    return res


def check_order(code, ld_re, st_re):
    """In-place operation: every block must be read before it is written."""
    for i, s in enumerate(code):
        m = re.match(st_re, s)
        if m:
            off = m[1]
            later = [t for t in code[i + 1:] if re.match(ld_re.replace("OFF", off), t)]
            if later:
                sys.exit(f"gen.py: block at {off} is read after it is written: {later[0]}")


# ---------------------------------------------------------------- SVE words (Go has no SVE mnemonics)

def whilelo_b(p, xn, xm):
    return f"WORD ${0x25201C00 | xm << 16 | xn << 5 | p:#08x} // whilelo p{p}.b, x{xn}, x{xm}"


def ld1b(zt, p, xn):
    return f"WORD ${0xA400A000 | p << 10 | xn << 5 | zt:#08x} // ld1b {{z{zt}.b}}, p{p}/z, [x{xn}]"


def st1b(zt, p, xn):
    return f"WORD ${0xE400E000 | p << 10 | xn << 5 | zt:#08x} // st1b {{z{zt}.b}}, p{p}, [x{xn}]"


def eor_pm(zdn, p, zm):
    return f"WORD ${0x04190000 | p << 10 | zm << 5 | zdn:#08x} // eor z{zdn}.b, p{p}/m, z{zdn}.b, z{zm}.b"


# ---------------------------------------------------------------- function

def body_loop(nr, lbl):
    """Main loop for one key size; jumps to the common code after it."""
    if ENC:
        # prologue: the first eight blocks, nothing to hash yet
        emit(f"// AES-{nr * 32 - 192}: eight blocks per iteration")
        code = allocate(aes_stream(nr, SRC, 0, 0), TEMPS)
        emit(*code)
        emit(f"ADD $128, {SRC}", f"ADD $128, {DST}", f"SUB $128, {LEN}",
             f"CMP $128, {LEN}", "BLT encTail")
        if ALIGN:
            emit(f"PCALIGN ${ALIGN}")
        emit(f"{lbl}:")
        aes = [] if NOAES else aes_stream(nr, SRC, 0, 0)
        gh = [] if NOGHASH else ghash_stream(DST, -128)
        code = allocate(merge(aes, gh, GH_START, GH_END), TEMPS)
        emit(*code)
        emit(f"ADD $128, {SRC}", f"ADD $128, {DST}", f"SUB $128, {LEN}",
             f"CMP $128, {LEN}", f"BGE {lbl}", "B encTail")
    else:
        emit(f"// AES-{nr * 32 - 192}: eight blocks per iteration")
        if ALIGN:
            emit(f"PCALIGN ${ALIGN}")
        emit(f"{lbl}:")
        aes = [] if NOAES else aes_stream(nr, SRC, 0, 0)
        gh = [] if NOGHASH else ghash_stream(SRC, 0)
        code = allocate(merge(aes, gh, GH_START, GH_END), TEMPS)
        check_order(code, r"FMOVQ OFF\(R2\)", r"FMOVQ F\d+, (\d+)\(R1\)")
        emit(*code)
        emit(f"ADD $128, {SRC}", f"ADD $128, {DST}", f"SUB $128, {LEN}",
             f"CMP $128, {LEN}", f"BGE {lbl}", "B rest")


def aes_one(lbl):
    """AES of V0 with all round keys: K0..K9 V8..V17, K10..K13 in V1..V4"""
    s = []
    for r in range(9):
        s += [f"AESE V{KR[r]}.B16, V0.B16", "AESMC V0.B16, V0.B16"]
    s += [f"AESE V{KR[9]}.B16, V0.B16",
          f"TBZ $4, {NR}, {lbl}",
          "AESMC V0.B16, V0.B16", "AESE V1.B16, V0.B16", "AESMC V0.B16, V0.B16", "AESE V2.B16, V0.B16",
          f"TBZ $3, {NR}, {lbl}",
          "AESMC V0.B16, V0.B16", "AESE V3.B16, V0.B16", "AESMC V0.B16, V0.B16", "AESE V4.B16, V0.B16",
          f"{lbl}:"]
    return s


def ghash_one(x):
    """products of block x (internal form) with the table entry at R9, R9 += 32"""
    return ["VLD1.P 32(R9), [V6.B16, V7.B16]",
            f"VEXT $8, V{x}.B16, V{x}.B16, V26.B16",
            f"VEOR V{x}.B16, V26.B16, V26.B16",
            f"VPMULL V{x}.D1, V6.D1, V27.Q1",
            f"VPMULL2 V{x}.D2, V6.D2, V28.Q1",
            "VPMULL V26.D1, V7.D1, V29.Q1",
            f"VEOR V27.B16, V{ACC1}.B16, V{ACC1}.B16",
            f"VEOR V28.B16, V{ACC0}.B16, V{ACC0}.B16",
            f"VEOR V29.B16, V{ACCM}.B16, V{ACCM}.B16"]


def function():
    emit(f"// func {NAME}(productTable *[256]byte, dst, src []byte, ctr, T *[16]byte, ks []uint32)")
    emit(f"TEXT ·{NAME}{SUFFIX}(SB), NOSPLIT, $0-96")
    emit(f"MOVD productTable+0(FP), {PTBL}", f"MOVD dst_base+8(FP), {DST}",
         f"MOVD src_base+32(FP), {SRC}", f"MOVD src_len+40(FP), {LEN}",
         "MOVD ctr+56(FP), R4", f"MOVD T+64(FP), {TPTR}",
         f"MOVD ks_base+72(FP), {KS}", f"MOVD ks_len+80(FP), {NR}")
    emit(f"VLD1 (R4), [V{CTR}.B16]", f"VLD1 ({TPTR}), [V{ACCR}.B16]",
         f"MOVD {KS}, R9",
         f"VLD1.P 64(R9), [V8.B16, V9.B16, V10.B16, V11.B16]",
         f"VLD1.P 64(R9), [V12.B16, V13.B16, V14.B16, V15.B16]",
         f"VLD1 (R9), [V16.B16, V17.B16]",
         f"ADD {NR}<<2, {KS}, R9",
         f"FMOVQ -16(R9), F{KLAST}",
         "MOVD $gcmConst<>(SB), R11",
         f"FMOVQ 16(R11), F{INC}",
         f"VREV32 V{CTR}.B16, V{CTR}.B16",
         f"VADD V{INC}.S4, V{CTR}.S4, V{CTR}.S4",
         f"CMP $128, {LEN}",
         "BLT rest",
         f"TBZ $4, {NR}, start128",
         f"TBZ $3, {NR}, start192")
    body_loop(14, "loop256")
    emit("start192:")
    body_loop(12, "loop192")
    emit("start128:")
    body_loop(10, "loop128")
    if ENC:
        emit("encTail:")
        emit("// GHASH of the last eight blocks")
        emit(*allocate(ghash_stream(DST, -128, REST_EOR3 or None), TEMPS))
    # the rest: up to 7 blocks and a partial block, one reduction
    emit("rest:",
         f"CBZ {LEN}, done",
         f"FMOVQ 16(R11), F{INC}",
         f"ADD $15, {LEN}, R9",
         "LSR $4, R9, R9",
         f"ADD $256, {PTBL}, R10",
         "SUB R9<<5, R10, R9",              # table entry of H^m
         f"VMOV V{ACCR}.B16, V31.B16",      # added to the first block only
         f"VEOR V{ACC0}.B16, V{ACC0}.B16, V{ACC0}.B16",
         f"VEOR V{ACC1}.B16, V{ACC1}.B16, V{ACC1}.B16",
         f"VEOR V{ACCM}.B16, V{ACCM}.B16, V{ACCM}.B16",
         f"TBZ $4, {NR}, restLoop",
         f"ADD $160, {KS}, R10",
         "VLD1.P 32(R10), [V1.B16, V2.B16]",
         f"TBZ $3, {NR}, restLoop",
         "VLD1 (R10), [V3.B16, V4.B16]")
    if ALIGN:
        emit(f"PCALIGN ${ALIGN}")
    emit("restLoop:", f"CMP $16, {LEN}", "BLT restTail",
         f"VREV32 V{CTR}.B16, V0.B16",
         f"VADD V{INC}.S4, V{CTR}.S4, V{CTR}.S4",
         f"VLD1.P 16({SRC}), [V5.B16]")
    emit(*aes_one("restLast"))
    emit(*xor3(V(KLAST), "V5", "V0", "V0", EOR3_FIN or REST_EOR3))
    emit(f"VST1.P [V0.B16], 16({DST})",
         f"VREV64 V{0 if ENC else 5}.B16, V5.B16",
         "VEOR V31.B16, V5.B16, V5.B16",
         "VEOR V31.B16, V31.B16, V31.B16")
    emit(*ghash_one(5))
    emit(f"SUB $16, {LEN}", "B restLoop")
    emit("restTail:", f"CBZ {LEN}, restReduce",
         f"VREV32 V{CTR}.B16, V0.B16")
    emit(*aes_one("tailLast"))
    emit(f"VEOR V{KLAST}.B16, V0.B16, V0.B16",
         whilelo_b(0, 31, 3),
         ld1b(5, 0, 2))
    if ENC:
        emit(eor_pm(5, 0, 0))
        emit(st1b(5, 0, 1) if FLAVOR == "golang" else f"FMOVQ F5, ({DST})")
    else:
        emit("VEOR V5.B16, V0.B16, V0.B16", st1b(0, 0, 1))
    emit("VREV64 V5.B16, V5.B16", "VEOR V31.B16, V5.B16, V5.B16")
    emit(*ghash_one(5))
    emit("restReduce:")
    emit(*allocate(reduction(REST_EOR3 or None), TEMPS))
    emit("done:", f"VST1 [V{ACCR}.B16], ({TPTR})", "RET")


def function_data():
    pv = FLAVOR == "polyval"
    if pv:
        emit("// func polyvalBlocksUpdateAsm(table *polyvalAsmTable, y *[16]byte, blocks []byte)")
        emit(f"TEXT ·polyvalBlocksUpdateAsm{SUFFIX}(SB), NOSPLIT, $0-40")
        emit(f"MOVD table+0(FP), {PTBL}", f"MOVD y+8(FP), {TPTR}",
             f"MOVD blocks_base+16(FP), {SRC}", f"MOVD blocks_len+24(FP), {LEN}",
             "MOVD $gcmConst<>(SB), R11",
             f"FMOVQ ({TPTR}), F{ACCR}", REV(f"V{ACCR}"),
             f"CMP $128, {LEN}", "BLT rest")
    else:
        emit("// func gcmAesData(productTable *[256]byte, data []byte, T *[16]byte)")
        emit(f"TEXT ·gcmAesData{SUFFIX}(SB), NOSPLIT, $0-40")
        emit(f"MOVD productTable+0(FP), {PTBL}", f"MOVD data_base+8(FP), {SRC}",
             f"MOVD data_len+16(FP), {LEN}", f"MOVD T+32(FP), {TPTR}",
             "MOVD $gcmConst<>(SB), R11",
             f"VEOR V{ACCR}.B16, V{ACCR}.B16, V{ACCR}.B16",
             f"CMP $128, {LEN}", "BLT rest")
    emit("// eight blocks per iteration, one reduction")
    emit("loop:")
    emit(*allocate(ghash_stream(SRC, 0), TEMPS))
    emit(f"ADD $128, {SRC}", f"SUB $128, {LEN}", f"CMP $128, {LEN}", "BGE loop")
    if pv:  # whole blocks only, a remainder is ignored
        emit("rest:", f"LSR $4, {LEN}, R9", "CBZ R9, done", f"AND $~15, {LEN}")
    else:
        emit("rest:", f"CBZ {LEN}, done", f"ADD $15, {LEN}, R9", "LSR $4, R9, R9")
    emit(
         f"ADD $256, {PTBL}, R10",
         "SUB R9<<5, R10, R9",              # table entry of H^m
         f"VMOV V{ACCR}.B16, V31.B16",      # added to the first block only
         f"VEOR V{ACC0}.B16, V{ACC0}.B16, V{ACC0}.B16",
         f"VEOR V{ACC1}.B16, V{ACC1}.B16, V{ACC1}.B16",
         f"VEOR V{ACCM}.B16, V{ACCM}.B16, V{ACCM}.B16")
    emit("restLoop:", f"CMP $16, {LEN}", "BLT restTail",
         f"VLD1.P 16({SRC}), [V5.B16]",
         REV("V5"),
         "VEOR V31.B16, V5.B16, V5.B16",
         "VEOR V31.B16, V31.B16, V31.B16")
    emit(*ghash_one(5))
    emit(f"SUB $16, {LEN}", "B restLoop")
    emit("restTail:")
    if not pv:
        emit(f"CBZ {LEN}, restReduce",
             whilelo_b(0, 31, 3),
             ld1b(5, 0, 2),
             "VREV64 V5.B16, V5.B16", "VEOR V31.B16, V5.B16, V5.B16")
        emit(*ghash_one(5))
    emit("restReduce:")
    emit(*allocate(reduction(REST_EOR3 or None), TEMPS))
    emit("done:")
    if pv:
        emit(REV(f"V{ACCR}"))
    emit(f"VST1 [V{ACCR}.B16], ({TPTR})", "RET")


print("""// Code generated by csrc/gen.py; DO NOT EDIT.

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Written for this port; the GHASH representation and the table layout are those of
// Go's gcm_arm64.s.

//go:build !purego

#include "textflag.h"

// the reduction polynomial, then k = 1..8 in the last 32-bit lane (counter increments)
DATA gcmConst<>+0x00(SB)/8, $0xC200000000000000
DATA gcmConst<>+0x08(SB)/8, $0
""" + "".join(f"DATA gcmConst<>+0x{16 * k:02x}(SB)/8, $0\nDATA gcmConst<>+0x{16 * k + 8:02x}(SB)/8, $0x{k:08x}00000000\n" for k in range(1, 9)) + """GLOBL gcmConst<>(SB), (NOPTR+RODATA), $144
""")
(function_data if DATA else function)()
for name, o in VARIANTS:
    configure(dict(OPT, **o, suffix="_" + name))
    out.append("")
    (function_data if DATA else function)()
print("\n".join(out))
