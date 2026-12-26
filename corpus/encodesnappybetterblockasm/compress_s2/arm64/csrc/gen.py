#!/usr/bin/env python3
# Block encoders of S2 and Snappy: gen.py <function name>
# The searches, the order of the table updates and the encoding are those of _generate/gen.go
# in github.com/klauspost/compress/s2, so the output is the same.
import sys

name = sys.argv[1]
MAX = (1 << 32) - 1
# table bits, skip shift, bytes that are hashed, longest input
FAST = {
    "encodeBlockAsm": (14, 6, 6, MAX), "encodeBlockAsm4MB": (14, 6, 6, 4 << 20), "encodeBlockAsm12B": (12, 5, 5, 16383),
    "encodeBlockAsm10B": (10, 5, 4, 4095), "encodeBlockAsm8B": (8, 4, 4, 511),
    "encodeSnappyBlockAsm": (14, 6, 6, MAX), "encodeSnappyBlockAsm64K": (14, 6, 6, 65535), "encodeSnappyBlockAsm12B": (12, 5, 5, 16383),
    "encodeSnappyBlockAsm10B": (10, 5, 4, 4095), "encodeSnappyBlockAsm8B": (8, 4, 4, 511),
    "calcBlockSize": (13, 5, 6, MAX), "calcBlockSizeSmall": (9, 4, 4, 1024),
}
# bits of the table for long and short matches, skip shift, bytes that are hashed for long matches, longest input, longest skip
BETTER = {
    "encodeBetterBlockAsm": (17, 14, 7, 7, MAX, 100), "encodeBetterBlockAsm4MB": (17, 14, 7, 7, 4 << 20, 100),
    "encodeBetterBlockAsm12B": (14, 12, 6, 6, 16383, 0), "encodeBetterBlockAsm10B": (12, 10, 5, 6, 4095, 0), "encodeBetterBlockAsm8B": (10, 8, 4, 6, 511, 0),
    "encodeSnappyBetterBlockAsm": (17, 14, 7, 7, MAX, 100), "encodeSnappyBetterBlockAsm64K": (16, 13, 7, 7, 65535, 0),
    "encodeSnappyBetterBlockAsm12B": (14, 12, 6, 6, 16383, 0), "encodeSnappyBetterBlockAsm10B": (12, 10, 5, 6, 4095, 0), "encodeSnappyBetterBlockAsm8B": (10, 8, 4, 6, 511, 0),
}
calc = name.startswith("calc")
snappy = calc or "Snappy" in name
isBetter = name in BETTER
if isBetter: tb, sb, skip, hb, maxLen, maxSkip = BETTER[name]
else: tb, skip, hb, maxLen = FAST[name]
maxOffset = maxLen - 1
margin = 6 if isBetter and not snappy else 9
overhead = 3 if maxLen < 1 << 16 else 4 if maxLen < 1 << 24 else 5
PRIME = {4: 2654435761, 5: 889523592379, 6: 227718039650203, 7: 58295818150454627}
far = maxOffset >= 65536
k = min(24, (maxLen - 1).bit_length())   # bits of a position in the table, above them are bits that depend on the 4 bytes there

def n(r): return 31 if r == "ZR" else int(r[1:])
def x(r): return "xzr" if r == "ZR" else f"x{n(r)}"
def W(w, t): return f"WORD $0x{w:08x} // {t}"
def whilelo(p, a, b): return W(0x25201c00 | n(b) << 16 | n(a) << 5 | p, f"whilelo p{p}.b, {x(a)}, {x(b)}")
def ptrue(p): return W(0x2518e3e0 | p, f"ptrue p{p}.b")
def ld1b(z, p, a): return W(0xa400a000 | p << 10 | n(a) << 5 | z, f"ld1b {{ z{z}.b }}, p{p}/z, [{x(a)}]")
def ld1bx(z, p, a, o): return W(0xa4004000 | n(o) << 16 | p << 10 | n(a) << 5 | z, f"ld1b {{ z{z}.b }}, p{p}/z, [{x(a)}, {x(o)}]")
def st1b(z, p, a): return W(0xe400e000 | p << 10 | n(a) << 5 | z, f"st1b {{ z{z}.b }}, p{p}, [{x(a)}]")
def st1bx(z, p, a, o): return W(0xe4004000 | n(o) << 16 | p << 10 | n(a) << 5 | z, f"st1b {{ z{z}.b }}, p{p}, [{x(a)}, {x(o)}]")
def rdvl(r, i=1): return W(0x04bf5000 | i << 5 | n(r), f"rdvl {x(r)}, #{i}")
def incb(r): return W(0x0430e3e0 | n(r), f"incb {x(r)}")
def cmpne(d, g, a, b): return W(0x2400a010 | b << 16 | g << 10 | a << 5 | d, f"cmpne p{d}.b, p{g}/z, z{a}.b, z{b}.b")
def cmpeq(d, g, a, b): return W(0x2400a000 | b << 16 | g << 10 | a << 5 | d, f"cmpeq p{d}.b, p{g}/z, z{a}.b, z{b}.b")
def brkb(d, g, a): return W(0x25904000 | g << 10 | a << 5 | d, f"brkb p{d}.b, p{g}/z, p{a}.b")
def brkpb(d, g, a, b): return W(0x2500c010 | b << 16 | g << 10 | a << 5 | d, f"brkpb p{d}.b, p{g}/z, p{a}.b, p{b}.b")
def incp(r, a): return W(0x252c8800 | a << 5 | n(r), f"incp {x(r)}, p{a}.b")
def nands(d, g, a, b): return W(0x25c04210 | b << 16 | g << 10 | a << 5 | d, f"nands p{d}.b, p{g}/z, p{a}.b, p{b}.b")
def ldrz(z, a, i=0): return W(0x85804000 | (i & 7) << 10 | n(a) << 5 | z, f"ldr z{z}, [{x(a)}" + (f", #{i}, mul vl]" if i else "]"))

out, late = [], []          # late: code that is rarely needed goes behind the rest
def e(s, to=out): to.extend(l for l in s.strip("\n").split("\n") if l.strip())
def L(s): e(s, late)

# ---- literals: R14 bytes from R15 to R0, R0 moves on. Uses R13, R16, R19, F0-F3
def literals(p, end=None):
    if calc:
        e(f'''
	CMP   $60, R14
	BHI   {p}longliterals
	ADD   R14, R0, R0
	CMP   $0, R14
	CINC  NE, R0, R0
{p}literalsdone:''')
        L(f'''
{p}longliterals:
	SUB   $1, R14, R13
	ADD   R14, R0, R0
	ADD   $2, R0, R0
	CMP   $256, R13
	CINC  HS, R0, R0''')
        if maxLen >= 1 << 16: L('''
	LSR   $16, R13, R16
	CMP   $0, R16
	CINC  NE, R0, R0
	LSR   $24, R13, R16
	CMP   $0, R16
	CINC  NE, R0, R0''')
        L(f"	B     {p}literalsdone")
        return
    e(f'''
	CMP   R8, R14
	BHI   {p}longliterals
	{whilelo(0, "ZR", "R14")}
	SUB   $1, R14, R19
	ADD   $1, R0, R13
	{ld1b(0, 0, "R15")}
	LSL   $2, R19, R19
	ADD   R14, R0, R0
	CMP   $0, R14
	MOVB  R19, -1(R13)
	{st1b(0, 0, "R13")}
	CINC  NE, R0, R0
{p}literalsdone:''')
    L(f'''
{p}longliterals:	// more than one vector or 32 bytes
	SUB   $1, R14, R13
	CMP   $60, R13
	BHS   {p}tag2
	LSL   $2, R13, R13
	MOVB  R13, (R0)
	ADD   $1, R0, R0
	B     {p}copy
{p}tag2:
	CMP   $256, R13
	BHS   {p}tag3
	MOVD  $0xf0, R16
	MOVB  R13, 1(R0)
	MOVB  R16, (R0)
	ADD   $2, R0, R0
	B     {p}copy
{p}tag3:''')
    if maxLen >= 1 << 16: L(f'''
	LSR   $16, R13, R16
	CBNZ  R16, {p}tag4''')
    L(f'''
	MOVD  $0xf4, R16
	MOVH  R13, 1(R0)
	MOVB  R16, (R0)
	ADD   $3, R0, R0
	B     {p}copy''')
    if maxLen >= 1 << 16:
        L(f"{p}tag4:")
        if maxLen >= 1 << 24: L(f'''
	LSR   $24, R13, R16
	CBNZ  R16, {p}tag5''')
        L(f'''
	MOVD  $0xf8, R16
	ORR   R13<<8, R16, R16
	MOVW  R16, (R0)
	ADD   $4, R0, R0
	B     {p}copy''')
    if maxLen >= 1 << 24: L(f'''
{p}tag5:
	MOVD  $0xfc, R16
	MOVW  R13, 1(R0)
	MOVB  R16, (R0)
	ADD   $5, R0, R0''')
    L(f'''
{p}copy:
	MOVD  R14, R19
	SUBS  $64, R14, R14
	BLO   {p}copyrest
{p}copy64:
	FMOVQ (R15), F0
	FMOVQ 16(R15), F1
	FMOVQ 32(R15), F2
	FMOVQ 48(R15), F3
	ADD   $64, R15, R15
	SUBS  $64, R14, R14
	FMOVQ F0, (R0)
	FMOVQ F1, 16(R0)
	FMOVQ F2, 32(R0)
	FMOVQ F3, 48(R0)
	ADD   $64, R0, R0
	BHS   {p}copy64
{p}copyrest:
	ADDS  $64, R14, R14
	BEQ   {p}copyend
	MOVD  ZR, R16
	{whilelo(0, "ZR", "R14")}
{p}copyvector:
	{ld1bx(0, 0, "R15", "R16")}
	{st1bx(0, 0, "R0", "R16")}
	{incb("R16")}
	{whilelo(0, "R16", "R14")}
	BMI   {p}copyvector
	ADD   R14, R0, R0
{p}copyend:
	MOVD  R19, R14
	B     {p}literalsdone''')

# ---- bytes in front of the match that are equal as well
# R10, R11: pointers to the position and the candidate, R4 nextEmit -> R14 literals that remain. Uses R12, R13, R15-R17, R19
def backward(p):
    e(f"""
	SUB   R1, R10, R14
	SUB   R1, R11, R17
	SUB   R4, R14, R14		// so many at most
	CMP   $(8+2), R17
	BLT   {p}bytes0
	MOVD  -8(R10), R12
	MOVD  -8(R11), R13
	EOR   R13, R12, R12
	CLZ   R12, R12
	LSR   $3, R12, R12
	CMP   R14, R12
	CSEL  HI, R14, R12, R12
	CMP   $8, R12
	BEQ   {p}back8
{p}backdone:
	SUB   R12, R14, R14""")
    L(f"""
{p}back8:	// R12 bytes are equal
	SUB   R12, R17, R13
	CMP   $(8+2), R13
	BLT   {p}bytes
	SUB   R12, R10, R15
	SUB   R12, R11, R16
	MOVD  -8(R15), R15
	MOVD  -8(R16), R16
	EOR   R16, R15, R15
	CLZ   R15, R15
	ADD   R15>>3, R12, R12
	LSR   $3, R15, R15
	CMP   R14, R12
	CSEL  HI, R14, R12, R12
	BHS   {p}backdone
	CMP   $8, R15
	BEQ   {p}back8
	B     {p}backdone
{p}bytes0:
	MOVD  ZR, R12
{p}bytes:
	CMP   R14, R12
	BHS   {p}backdone
	SUB   R12, R17, R13
	CMP   $2, R13
	BEQ   {p}backdone
	SUB   R12, R10, R15
	SUB   R12, R11, R16
	MOVBU -1(R15), R15
	MOVBU -1(R16), R16
	CMP   R15, R16
	BNE   {p}backdone
	ADD   $1, R12, R12
	B     {p}bytes""")

# ---- end of a match: from {start} bytes behind the pointers R10 and R11 on -> R20 position of the first difference
# Uses R12-R17, R19 and R22, R23
def extend(p, done, to=L):
    to(f"""
	ADD   R1, R5, R22
	ADD   $8, R22, R22		// end of src
	SUB   R1, R19, R20
	SUB   R19, R22, R22
	SUBS  $16, R22, R22
	BLO   {p}tail
	ADD   $128, R20, R23
{p}loop16:
	MOVD  (R19), R13
	MOVD  (R17), R14
	MOVD  8(R19), R15
	MOVD  8(R17), R16
	EOR   R14, R13, R13
	EOR   R16, R15, R15
	CBNZ  R13, {p}first
	CBNZ  R15, {p}second
	ADD   $16, R20, R20
	ADD   $16, R19, R19
	ADD   $16, R17, R17
	SUBS  $16, R22, R22
	BLO   {p}tail
	CMP   R23, R20
	BNE   {p}loop16
	{rdvl("R15", 4)}	// a long match: go on with four vectors at a time
	ADD   $16, R22, R14
	{ptrue(0)}
	SUBS  R15, R14, R14		// bytes left after the next four vectors
	BLO   {p}loop16
{p}vectors:
	{ldrz(0, "R19", 0)}
	{ldrz(1, "R17", 0)}
	{ldrz(2, "R19", 1)}
	{ldrz(3, "R17", 1)}
	{cmpeq(1, 0, 0, 1)}
	{ldrz(4, "R19", 2)}
	{ldrz(5, "R17", 2)}
	{cmpeq(1, 1, 2, 3)}
	{ldrz(6, "R19", 3)}
	{ldrz(7, "R17", 3)}
	{cmpeq(2, 0, 4, 5)}
	{cmpeq(2, 2, 6, 7)}
	{nands(3, 0, 1, 2)}
	BNE   {p}differ
	ADD   R15, R20, R20
	ADD   R15, R19, R19
	ADD   R15, R17, R17
	CBZ   R14, {done}
	SUBS  R15, R14, R14
	BHS   {p}vectors
	ADD   R14, R20, R20		// the last four vectors overlap the previous ones
	ADD   R14, R19, R19
	ADD   R14, R17, R17
	MOVD  ZR, R14
	B     {p}vectors
{p}differ:	// add the number of equal bytes in front of the first difference
	{cmpne(1, 0, 0, 1)}
	{cmpne(2, 0, 2, 3)}
	{cmpne(3, 0, 4, 5)}
	{cmpne(4, 0, 6, 7)}
	{brkb(1, 0, 1)}
	{brkpb(2, 0, 1, 2)}
	{brkpb(3, 0, 2, 3)}
	{incp("R20", 1)}
	{brkpb(4, 0, 3, 4)}
	{incp("R20", 2)}
	{incp("R20", 3)}
	{incp("R20", 4)}
	B     {done}
{p}first:
	RBIT  R13, R13
	CLZ   R13, R13
	ADD   R13>>3, R20, R20
	B     {done}
{p}second:
	RBIT  R15, R15
	CLZ   R15, R15
	ADD   $8, R20, R20
	ADD   R15>>3, R20, R20
	B     {done}
{p}tail:	// R22 = bytes left - 16
	TBZ   $3, R22, {p}tail4
	MOVD  (R19), R13
	MOVD  (R17), R14
	EOR   R14, R13, R13
	CBNZ  R13, {p}first
	ADD   $8, R19, R19
	ADD   $8, R17, R17
	ADD   $8, R20, R20
{p}tail4:
	TBZ   $2, R22, {p}tail2
	MOVWU (R19), R13
	MOVWU (R17), R14
	EOR   R14, R13, R13
	CBNZ  R13, {p}first
	ADD   $4, R19, R19
	ADD   $4, R17, R17
	ADD   $4, R20, R20
{p}tail2:
	TBZ   $1, R22, {p}tail1
	MOVHU (R19), R13
	MOVHU (R17), R14
	EOR   R14, R13, R13
	CBNZ  R13, {p}first
	ADD   $2, R19, R19
	ADD   $2, R17, R17
	ADD   $2, R20, R20
{p}tail1:
	TBZ   $0, R22, {done}
	MOVBU (R19), R13
	MOVBU (R17), R14
	CMP   R13, R14
	CINC  EQ, R20, R20
	B     {done}""")

def store(op, r, a):  # nothing is written when only the size is wanted
    return "" if calc else f"	{op}  {r}, {a}"

# ---- codes for a copy of R13 bytes from R6 bytes back. Uses R14-R17, R19
# one: the offset is always 1. rest: label of existing code for a repeat with the same end
def copycode(p, end, one=False, rest=None):
    short = f'''
	LSL   $2, R13, R14
	LSR   $8, R6, R15
	ADD   R6<<8, R14, R14
	SUB   $2, R14, R16		// (length-1)<<2|2, offset, offset>>8
	ADD   R15<<5, R14, R14
	SUB   $15, R14, R14		// offset>>8<<5|(length-4)<<2|1, offset'''
    two = '''
	LSR   $11, R6, R15
	CMP   $12, R13
	CCMP  LO, R15, $0, $0''' if maxOffset >= 2048 else '''
	CMP   $11, R13			// offsets are always below 2048
	CSET  HI, R15
	CMP   $0, R15'''
    if far:
        short = short + '''
	LSR   $16, R6, R17
	CMP   $0, R17
	CINC  NE, R16, R16		// (length-1)<<2|3 and 4 bytes of offset
	CSET  NE, R19
	LSL   $1, R19, R19''' + two + f'''
	CSEL  EQ, R14, R16, R16
	CSEL  EQ, ZR, R19, R19
	CINC  NE, R19, R19
{store("MOVD", "R16", "(R0)")}
	ADD   $2, R0, R0
	ADD   R19, R0, R0'''
    else:
        short = short + two + f'''
	CSEL  EQ, R14, R16, R16
	ADD   $2, R0, R0
{store("MOVW", "R16", "-2(R0)")}
	CINC  NE, R0, R0'''
    e(f'''
	CMP   $64, R13
	BHI   {p}over64
{p}short:
{short}
{end}''')
    ret = end.strip().split("\n")[-1].rstrip(":") if end.strip().endswith(":") else end.strip().split()[-1]
    L(f"{p}over64:")
    if snappy:
        if far: L(f'''
	LSR   $16, R6, R14
	CBNZ  R14, {p}far64''')
        L(f'''
	MOVD  $0xee, R14
	ORR   R6<<8, R14, R14
{p}near60:	// 60 bytes with each code of 3 bytes, 5 to 64 are left
{store("MOVW", "R14", "(R0)")}
	ADD   $3, R0, R0
	SUB   $60, R13, R13
	CMP   $64, R13
	BHI   {p}near60
	B     {p}short''')
        if far: L(f'''
{p}far64:	// 64 bytes with each code of 5 bytes, 1 to 64 are left
	MOVD  $0xff, R14
{p}far64loop:
{store("MOVB", "R14", "(R0)")}
{store("MOVW", "R6", "1(R0)")}
	ADD   $5, R0, R0
	SUB   $64, R13, R13
	CMP   $64, R13
	BHI   {p}far64loop
	B     {p}short''')
        return
    to = rest or p + "rest"
    if far and not one: L(f'''
	LSR   $16, R6, R14
	CBNZ  R14, {p}far64''')
    if maxOffset >= 2048 and not one: L(f'''
	CMP   $2048, R6
	BHS   {p}near60''')
    L(f'''
	LSR   $8, R6, R14		// 8 bytes with a code of 2 bytes, the rest is a repeat
	MOVB  R6, 1(R0)
	LSL   $5, R14, R14
	ADD   $0x11, R14, R14
	SUB   $8, R13, R13
	MOVB  R14, (R0)
	ADD   $2, R0, R0
	B     {to}''')
    if maxOffset >= 2048 and not one: L(f'''
{p}near60:	// 60 bytes with a code of 3 bytes, the rest is a repeat
	MOVD  $0xee, R14
	ORR   R6<<8, R14, R14
	SUB   $60, R13, R13
	MOVW  R14, (R0)
	ADD   $3, R0, R0
	B     {to}''')
    if far and not one: L(f'''
{p}far64:	// 64 bytes with a code of 5 bytes, the rest is a repeat unless it is too short
	MOVD  $0xff, R14
	MOVW  R6, 1(R0)
	SUB   $64, R13, R13
	MOVB  R14, (R0)
	ADD   $5, R0, R0
	CBZ   R13, {ret}
	CMP   $4, R13
	BLO   {p}short
	{"B     " + rest if rest else ""}''')
    if rest: return
    L(f"{p}rest:")
    repeatcode(p + "rest", f"	B     {ret}", L)

# ---- repeat codes for R13 bytes with the offset R6
def repeatcode(p, end, to=e):
    #  4..8:                     (length-4)<<2|1, 0
    #  9..11 and offset < 2048:  offset>>8<<5|(length-4)<<2|1, offset
    #  others up to 263:         5<<2|1, 0, length-8
    to(f'''
	CMP   $263, R13
	BHI   {p}long
{p}short:
	LSL   $2, R13, R14
	SUB   $15, R14, R14''')
    if maxLen >= 2048: to(f'''
	LSR   $8, R6, R15
	ADD   R6<<8, R14, R16
	LSR   $11, R6, R17
	ADD   R15<<5, R16, R16
	CMP   $8, R13
	CSEL  LS, R14, R16, R16
	CSEL  LS, ZR, R17, R17
	CMP   $12, R13
	CCMP  LO, R17, $0, $0
	SUB   $8, R13, R14
	MOVD  $0x15, R15
	ORR   R14<<16, R15, R15
	CSEL  EQ, R16, R15, R15
	ADD   $2, R0, R0
	MOVW  R15, -2(R0)
	CINC  NE, R0, R0''')
    else: to(f'''
	SUB   $8, R13, R16
	MOVD  $0x15, R15
	ORR   R16<<16, R15, R15
	CMP   $8, R13
	CSEL  LS, R14, R15, R15
	ADD   $2, R0, R0
	MOVW  R15, -2(R0)
	CINC  HI, R0, R0''')
    to(end)
    ret = end.strip().split("\n")[-1].rstrip(":") if end.strip().endswith(":") else end.strip().split()[-1]
    L(f'''
{p}long:
	SUB   $260, R13, R14''')
    if maxLen >= (1 << 16) + (1 << 8): L(f'''
	LSR   $16, R14, R15
	CBNZ  R15, {p}five''')
    L(f'''
	MOVD  $0x19, R15		// 6<<2|1, 0, 2 bytes of length-260
	ORR   R14<<16, R15, R15
	MOVW  R15, (R0)
	ADD   $4, R0, R0
	B     {ret}''')
    if maxLen >= (1 << 16) + (1 << 8):
        L(f"{p}five:")
        if maxLen >= 1 << 24: L(f'''
	MOVD  $(16842751+4), R15
	CMP   R15, R13
	BHS   {p}repeats''')
        L(f'''
	SUB   $65280, R14, R14
	MOVD  $0x1d, R15		// 7<<2|1, 0, 3 bytes of length-65540
	ORR   R14<<16, R15, R15
	LSR   $16, R14, R14
	MOVW  R15, (R0)
	MOVB  R14, 4(R0)
	ADD   $5, R0, R0
	B     {ret}''')
        if maxLen >= 1 << 24: L(f'''
{p}repeats:	// a code for 16842751 bytes, at least 4 are left
	MOVD  $0xfffb001d, R14
	MOVD  $0xff, R15
	MOVW  R14, (R0)
	MOVB  R15, 4(R0)
	ADD   $5, R0, R0
	MOVD  $16842751, R15
	SUB   R15, R13, R13
	CMP   $263, R13
	BHI   {p}long
	B     {p}short''')

args = "src []byte" if calc else "dst []byte, src []byte"
sp, rp, tp = (0, 32, 24) if calc else (24, 56, 48)
head = f'''
// Copyright 2016 The Snappy-Go Authors. All rights reserved.
// Copyright (c) 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Generated by csrc/gen.py {name}. DO NOT EDIT.

#include "textflag.h"
'''
def prologue(size):
    e(head)
    e(f'''
// func {name}({args}, tmp *[{size}]byte) int
//
// R0  {"bytes of output" if calc else "dst"}
// R1  src - 2: all positions are 2 higher, so that the start of a candidate can be moved back
// R2  s, the position in src
// R3  table: positions by the hash of the {hb} bytes there, in the low {k} bits;
//     above them bits of the product that is the hash{" for the long matches" if isBetter else ""}, they depend on the first 4 bytes only
// R4  nextEmit, the bytes in front of it are encoded
// R5  no match starts from here on: 8 bytes in front of the end of src
// R6  offset of the last match
// R7  limit for the output
// R8  up to so many literals are copied at once
// R9  prime for the hash
// {f"R23 end of the dense search, R24 prime for the short matches, R30 table for them: positions by the hash of 4 bytes" if isBetter else "R24 end of the dense search"}
// R25 from here on there are less than {28 if isBetter else 20} bytes
// R26 1<<{k}{", or 0 when src is longer: then there are only positions in the table" if plain else ""}
TEXT ·{name}(SB), NOSPLIT, ${16 if isBetter else 0}-{rp+8}
	MOVD  tmp+{tp}(FP), R3
	MOVD  src_base+{sp}(FP), R1
	MOVD  src_len+{sp+8}(FP), R24
	{"MOVD  ZR, R0" if calc else "MOVD  dst_base+0(FP), R0"}
	MOVD  ${PRIME[hb]}, R9
	MOVD  (R1), R10
	MUL   R9, R10, R10
	MOVD  $2, R4
	MOVD  $(1<<{k}), R26
	BFXIL $0, R4, ${k}, R10''')
    if plain: e('''
	CMP   R26, R24
	CSEL  HI, R4, R10, R10
	CSEL  HI, ZR, R26, R26''')
    e(f'''
	VDUP  R10, V0.S4		// every entry is position 0
	MOVD  R3, R10
	MOVD  ${size//128}, R11
clear:
	FMOVQ F0, (R10)
	FMOVQ F0, 16(R10)
	FMOVQ F0, 32(R10)
	FMOVQ F0, 48(R10)
	FMOVQ F0, 64(R10)
	FMOVQ F0, 80(R10)
	FMOVQ F0, 96(R10)
	FMOVQ F0, 112(R10)
	ADD   $128, R10, R10
	SUB   $1, R11, R11
	CBNZ  R11, clear
	SUB   $(8-2), R24, R5
	SUB   $({28 if isBetter else 20}-3), R24, R25
	SUB   ${margin}, R24, R7
	LSR   $5, R24, R8
	SUBW  R8, R7, R7
	ADD   R0, R7, R7
	SUB   $2, R1, R1
	{"" if calc else rdvl("R8")}
	{"" if calc else "MOVD  $32, R10"}
	{"" if calc else "CMP   R10, R8"}
	{"" if calc else "CSEL  HI, R10, R8, R8"}
''')
    if plain: e('''
	CMP   $0, R26
	CSEL  EQ, R26, R25, R25''')

def epilogue():
    e(f'''
remainder:	// the rest is literals
	SUB   R4, R5, R14
	ADD   $8, R14, R14''')
    literalcheck()
    literals("end")
    if not calc: e('''
	MOVD  dst_base+0(FP), R1
	SUB   R1, R0, R0''')
    e(f'''
return:
	MOVD  R0, ret+{rp}(FP)
	{"MOVD  (RSP), R30" if isBetter else ""}
	RET
incompressible:
	MOVD  ZR, R0
	B     return''')

def literalcheck():
    e(f"""
	ADD   R14, R0, R13
	ADD   R1, R4, R15
	ADD   ${overhead}, R13, R13
	CMP   R7, R13
	BHS   incompressible""")

ub = 8 * hb - tb
mask = f"$(1<<{k}-1)"
hits = """
	CMPW  R11, R12
	CCMPW NE, R22, R26, $0
	CCMPW HS, R23, R26, $0
	CCMPW HS, R15, R26, $0"""

def lookup():  # three positions from the 8 bytes in R11 on
    e(f"""
	LSR   $8, R11, R12
	LSR   $16, R11, R13
	MUL   R9, R11, R11
	MUL   R9, R12, R14
	MUL   R9, R13, R13
	UBFX  ${ub}, R11, ${tb}, R15
	UBFX  ${ub}, R14, ${tb}, R16
	UBFX  ${ub}, R13, ${tb}, R17
	MOVWU (R3)(R15<<2), R19		// the entries for s and s+1
	MOVWU (R3)(R16<<2), R20
	ADD   R15<<2, R3, R15
	ADD   R16<<2, R3, R16
	ADD   R17<<2, R3, R17
	EORW  R19, R11, R22		// below 1<<{k}: the 4 bytes there are probably the same
	EORW  R20, R14, R23
	ADD   $1, R2, R21
	BFXIL $0, R2, ${k}, R11
	BFXIL $0, R21, ${k}, R14
	MOVW  R11, (R15)
	MOVW  R14, (R16)
	SUB   R6, R21, R21
	MOVWU (R1)(R21), R11		// the bytes that would repeat the last offset at s+1
	MOVWU (R17), R21		// the entry for s+2
	EORW  R21, R13, R15""")

plain = maxLen > 1 << 24     # longer inputs than 1<<24 work without bits of the product in the table

def address(v, d):  # of the table entry for the bytes in v
    e(f"""
	MUL   R9, {v}, {d}
	UBFX  ${ub}, {d}, ${tb}, {d}
	ADD   {d}<<2, R3, {d}""")

def plainsearch():
    e("""
plain:	// the same search without bits of the product in the table
	MOVD  (R1)(R2), R11
	LSR   $8, R11, R12
	LSR   $16, R11, R13""")
    address("R11", "R14")
    address("R12", "R15")
    address("R13", "R17")
    e("""
	MOVWU (R14), R19
	MOVWU (R15), R20
	ADD   $1, R2, R21
	MOVW  R2, (R14)
	MOVW  R21, (R15)
	SUB   R6, R21, R16
	MOVWU (R1)(R16), R16
	MOVWU (R1)(R19), R22
	CMPW  R16, R12
	BEQ   repeat
	CMPW  R22, R11
	BEQ   plain0
	MOVWU (R17), R23
	ADD   $2, R2, R21
	MOVWU (R1)(R20), R22
	MOVW  R21, (R17)
	CMPW  R22, R12
	BEQ   plain1
	MOVWU (R1)(R23), R22
	CMPW  R22, R13
	BEQ   plain2
	MOVD  R10, R2
	B     general
plain2:
	ADD   $1, R2, R2
	MOVD  R23, R20
plain1:
	ADD   $1, R2, R2
	MOVD  R20, R19
plain0:
	ADD   R1, R2, R10
	ADD   R1, R19, R11
	B     any""")

def plainnext():
    e("""
plainnext:
	ADD   R1, R20, R10
	MOVD  -2(R10), R13
	SUB   $2, R20, R17
	LSR   $16, R13, R23""")
    address("R13", "R15")
    address("R23", "R16")
    e("""
	MOVWU (R16), R22
	MOVW  R17, (R15)
	MOVW  R20, (R16)
	B     nearcompare""")

def nextposition():
    e(f"""
	SUB   R4, R2, R10
	LSR   ${skip}, R10, R10
	ADD   $4, R2, R14
	ADD   R14, R10, R10
	CMP   R5, R10""")

def fast():
    prologue(4 << tb)
    e(f"""
	MOVD  $(1+2), R2
	MOVD  $1, R6
	B     search
nextsearch:
	ADD   $1, R2, R2
search:
	ADD   $(1<<{skip}), R4, R24
	CMP   R25, R24
	CSEL  GT, R25, R24, R24
	CMP   R24, R2
	BGE   general

dense:	// Three positions at once, near the last match: the next one is 4 bytes further
	ADD   R1, R2, R10
	MOVD  (R10), R11""")
    lookup()
    e(f"""
	SUB   $1, R20, R20		// as if the match started at s
	SUB   $2, R21, R16
	CMPW  R26, R23
	CSEL  LO, R20, R16, R16
	CMPW  R26, R22
	CSEL  LO, R19, R16, R16
	AND   {mask}, R16, R16
	ADD   R1, R16, R16
	MOVD  4(R16), R19		// where does it end?
	MOVD  4(R10), R20
	EOR   R20, R19, R19
	MOVD  12(R16), R20
	MOVD  12(R10), R14
	EOR   R14, R20, R20
{hits}
	BLO   found
	ADD   $2, R2, R15
	BFXIL $0, R15, ${k}, R13
	ADD   $4, R2, R2
	MOVW  R13, (R17)
	CMP   R24, R2
	BLT   dense

general:	// the same far from the last match or near the end of src""")
    nextposition()
    e("""
	BGE   remainder""")
    if plain: e("	CBZ   R26, plain")
    e("""
three:
	MOVD  (R1)(R2), R11""")
    lookup()
    e(f"""
{hits}
	BLO   foundfar
	ADD   $2, R2, R15
	BFXIL $0, R15, ${k}, R13
	MOVD  R10, R2
	MOVW  R13, (R17)""")
    nextposition()
    e(f"""
	BLT   three
	B     remainder""")
    if plain: plainsearch()
    e(f"""
foundfar:
	CMPW  R11, R12
	BEQ   repeat
	CMPW  R26, R23
	CSEL  LO, R20, R21, R16
	CMPW  R26, R22
	CSEL  LO, R19, R16, R16
	AND   {mask}, R16, R16
	CSET  HS, R14
	CCMPW HS, R23, R26, $0
	CINC  HS, R14, R14		// 0 to 2 positions further
	ADD   $2, R2, R19
	BFXIL $0, R19, ${k}, R13
	CMPW  R26, R22
	CSEL  LO, R21, R13, R13		// s+2 is not entered if the first candidate matches
	ADD   R1, R16, R11
	ADD   R1, R2, R10
	ADD   R14, R10, R10
	MOVWU (R11), R15
	MOVWU (R10), R12
	MOVW  R13, (R17)
	CMPW  R15, R12
	BNE   wrong
any:	// a match of at least 4 bytes at R10 and R11
	SUB   R11, R10, R6
	ADD   $4, R10, R19
	ADD   $4, R11, R17""")
    extend("m", "matched", e)
    e(f"""
found:
	CMPW  R11, R12
	BEQ   repeat
	CMP   $0, R19
	CSEL  EQ, R20, R19, R19
	ADD   $4, R2, R15
	ADD   $12, R2, R14
	CSEL  EQ, R14, R15, R15
	RBIT  R19, R14
	CLZ   R14, R14
	ADD   R14>>3, R15, R20		// the end of the match
	ADD   $2, R2, R15
	BFXIL $0, R15, ${k}, R13
	CMPW  R26, R22
	CSEL  LO, R21, R13, R13		// s+2 is not entered if the first candidate matches
	CSET  HS, R14
	CCMPW HS, R23, R26, $0
	CINC  HS, R14, R14		// the match starts 0 to 2 positions further
	ADD   R14, R10, R10
	ADD   R14, R16, R11
	MOVWU (R10), R12
	MOVWU (R11), R15
	MOVW  R13, (R17)
	CMPW  R12, R15
	BNE   wrong
	CBZ   R19, any
	SUB   R11, R10, R6
matched:	// from R10 to R20 as at R11
	CMP   R25, R20
	BGE   near
	ADD   R1, R20, R12		// Begin with the next step: enter the last two positions, look for a match right behind this one
	MOVD  -2(R12), R13
	SUB   $2, R20, R17
	LSR   $16, R13, R23
	MUL   R9, R13, R13
	MUL   R9, R23, R14
	UBFX  ${ub}, R13, ${tb}, R15
	UBFX  ${ub}, R14, ${tb}, R16
	MOVWU (R3)(R16<<2), R22
	ADD   R15<<2, R3, R15
	ADD   R16<<2, R3, R16
	BFXIL $0, R17, ${k}, R13
	EORW  R22, R14, R21
	BFXIL $0, R20, ${k}, R14
	MOVW  R13, (R15)
	MOVW  R14, (R16)
	AND   {mask}, R22, R22
near:""")
    backward("m")
    literalcheck()
    literals("m")
    e("""
	ADD   R4, R14, R13
	SUB   R13, R20, R13
copy:	// R13 bytes from R6 bytes back, up to R20""")
    e("	MOVD  R20, R4\n	MOVD  R20, R2")
    copycode("m", "mcopied:")
    e(f"""
	CMP   R7, R0
	BHS   incompressible
	CMP   R25, R20
	BGE   nearend
	ADD   R1, R20, R10
	ADD   R1, R22, R11
	MOVD  4(R10), R12
	MOVD  4(R11), R13
	EOR   R13, R12, R12
	MOVD  12(R10), R13
	MOVD  12(R11), R14
	EOR   R14, R13, R13
	CMPW  R26, R21
	BHS   nextsearch
	MOVWU (R11), R14		// a match without literals in front
	CMPW  R14, R23
	BNE   nextsearch
	SUB   R22, R20, R6
	CMP   $0, R12
	CSEL  EQ, R13, R12, R12
	ADD   $4, R20, R15
	ADD   $12, R20, R14
	CSEL  EQ, R14, R15, R15
	RBIT  R12, R14
	CLZ   R14, R14
	CBZ   R12, longnext
	ADD   R14>>3, R15, R20
nextmatched:	// from R4 to R20
	SUB   R4, R20, R13
	CMP   R25, R20
	BGE   copy
	ADD   R1, R20, R12
	MOVD  -2(R12), R19
	SUB   $2, R20, R17
	LSR   $16, R19, R23
	MUL   R9, R19, R19
	MUL   R9, R23, R14
	UBFX  ${ub}, R19, ${tb}, R15
	UBFX  ${ub}, R14, ${tb}, R16
	MOVWU (R3)(R16<<2), R22
	ADD   R15<<2, R3, R15
	ADD   R16<<2, R3, R16
	BFXIL $0, R17, ${k}, R19
	EORW  R22, R14, R21
	BFXIL $0, R20, ${k}, R14
	MOVW  R19, (R15)
	MOVW  R14, (R16)
	AND   {mask}, R22, R22
	B     copy

nearend:
	CMP   R5, R20
	BGE   remainder
	{"CBZ   R26, plainnext" if plain else ""}
	ADD   R1, R20, R10
	MOVD  -2(R10), R13
	SUB   $2, R20, R17
	LSR   $16, R13, R23
	MUL   R9, R13, R13
	MUL   R9, R23, R14
	UBFX  ${ub}, R13, ${tb}, R15
	UBFX  ${ub}, R14, ${tb}, R16
	ADD   R15<<2, R3, R15
	ADD   R16<<2, R3, R16
	MOVWU (R16), R22
	BFXIL $0, R17, ${k}, R13
	EORW  R22, R14, R21
	BFXIL $0, R20, ${k}, R14
	MOVW  R13, (R15)
	MOVW  R14, (R16)
	CMPW  R26, R21
	BHS   nextsearch
	AND   {mask}, R22, R22
nearcompare:
	MOVWU (R1)(R22), R14
	CMPW  R14, R23
	BNE   nextsearch
	ADD   R1, R22, R11
	SUB   R22, R20, R6
	ADD   $4, R10, R19
	ADD   $4, R11, R17
	B     longloop""")
    if plain: plainnext()
    L("""
longnext:	// 20 bytes are equal
	ADD   $20, R10, R19
	ADD   $20, R11, R17
longloop:""")
    extend("n", "nextmatched")
    L(f"""
wrong:	// the 4 bytes of the first hit differ, look at the candidates for s+1 and s+2
	MOVD  (R1)(R2), R12
	LSR   $8, R12, R14
	LSR   $16, R12, R15
	MUL   R9, R15, R13		// enter s+2
	ADD   $2, R2, R16
	BFXIL $0, R16, ${k}, R13
	MOVW  R13, (R17)
	MUL   R9, R14, R13
	EORW  R13, R23, R23
	AND   {mask}, R23, R22
	MOVWU (R1)(R22), R16
	ADD   $1, R2, R19
	CMPW  R16, R14
	BEQ   wrongend
	AND   {mask}, R21, R22
	MOVWU (R1)(R22), R16
	ADD   $1, R19, R19
	CMPW  R16, R15
	BEQ   wrongend
	SUB   R4, R2, R10
	ADD   $4, R2, R2
	ADD   R10>>{skip}, R2, R2
	B     search
wrongend:
	ADD   R1, R19, R10
	ADD   R1, R22, R11
	B     any""")
    e("""
repeat:	// the last offset again at s+1
	ADD   $1, R2, R10
	ADD   R1, R10, R10
	SUB   R6, R10, R11
	ADD   $4, R10, R19
	ADD   $4, R11, R17""")
    extend("r", "repeated", e)
    e("repeated:")
    backward("r")
    literalcheck()
    literals("r")
    e("""
	ADD   R4, R14, R13
	SUB   R13, R20, R13
	MOVD  R20, R2""")
    if snappy:
        e("	MOVD  R20, R4")
        copycode("r", "	B     search")
    else:
        e("""
	MOVD  R4, R14
	MOVD  R20, R4
	CMP   $2, R14
	BEQ   repeatascopy""")
        e("again:")
        repeatcode("again", "	B     search")
        e("repeatascopy:	// nothing to repeat for the decoder, the offset is 1")
        copycode("c", "	B     search", True, "again")
    epilogue()

def lookup2(tags=True):  # the entries of both tables for the 8 bytes at R2 -> entries R10, R11, bytes R22
    e(f"""
	MOVD  (R1)(R2), R22
	MUL   R9, R22, R13
	MULW  R24, R22, R15
	UBFX  ${ub}, R13, ${tb}, R16
	LSRW  ${32-sb}, R15, R17
	MOVWU (R3)(R16<<2), R10
	MOVWU (R30)(R17<<2), R11
	ADD   R16<<2, R3, R16
	ADD   R17<<2, R30, R17""")
    if tags: e(f"""
	EORW  R10, R13, R12		// below 1<<{k}: the 4 bytes there are probably the same
	EORW  R11, R13, R21
	BFXIL $0, R2, ${k}, R13
	MOVW  R13, (R16)
	MOVW  R13, (R17)""")
    else: e("""
	MOVW  R2, (R16)
	MOVW  R2, (R17)
	MOVWU (R1)(R10), R12
	MOVWU (R1)(R11), R21""")

hit2 = """
	CMPW  R26, R12
	CCMPW HS, R21, R26, $0"""

def nextposition2(r, e=e):  # uses R13
    e(f"""
	SUB   R4, R2, {r}
	LSR   ${skip}, {r}, {r}""")
    if maxSkip: e(f"""
	MOVD  ${maxSkip-1}, R13
	CMP   R13, {r}
	CSEL  HI, R13, {r}, {r}""")
    e(f"""
	ADD   $1, R2, R13
	ADD   R13, {r}, {r}""")

# R2 s, R22 the 8 bytes there, R10 and R11 the entries -> R10, R11 pointers to match and candidate, R20 end of the match
# dense: at least 28 bytes are left, lengths up to 24 are found without a branch
def choose(p, dense, to, tags=True, e=e):
    e(f"{p}:")
    if tags: e(f"""
	AND   {mask}, R10, R10
	AND   {mask}, R11, R11""")
    e(f"""
	ADD   R1, R10, R16
	ADD   R1, R11, R17
	MOVD  (R1)(R10), R12
	MOVD  (R1)(R11), R13
	ADD   R1, R2, R10
	LSR   $8, R22, R14
	{"MOVD  8(R16), R19" if dense else ""}
	{"MOVD  8(R17), R20" if dense else ""}
	{"MOVD  8(R10), R15" if dense else ""}
	MUL   R9, R14, R14		// for a long match at s+1
	EOR   R22, R12, R12
	EOR   R22, R13, R13
	CMPW  $0, R12
	CCMP  EQ, R13, $0, $4
	CCMP  EQ, R12, $0, $4
	CSEL  EQ, R16, R17, R11		// 8 equal bytes, 4 equal bytes, always the candidate for long matches first
	CSEL  EQ, R12, R13, R12
	{"CSEL  EQ, R19, R20, R20" if dense else ""}
	{"EOR   R15, R20, R20" if dense else ""}
	UBFX  ${ub}, R14, ${tb}, R15
	CCMP  NE, R12, $0, $4
	MOVWU (R3)(R15<<2), R16
	CCMPW NE, R12, $0, $0		// EQ: only the short one, and it has less than 8 equal bytes
	ADD   R15<<2, R3, R15
	ADD   $1, R2, R17""")
    if tags: e(f"""
	EORW  R16, R14, R19
	BFXIL $0, R17, ${k}, R14
	CSEL  EQ, R14, R16, R14
	MOVW  R14, (R15)		// then s+1 is entered for long matches
	CCMPW EQ, R19, R26, $2
	BLO   {p}next
	CBNZW R12, {p}none""")
    else: e(f"""
	CSEL  EQ, R17, R16, R14
	MOVW  R14, (R15)
	BEQ   {p}next""")
    e(f"{p}end:")
    if dense: e(f"""
	MOVD  16(R11), R13
	MOVD  16(R10), R14
	SUB   R1, R10, R15
	CMP   $0, R12
	CSEL  EQ, R20, R12, R20
	ADD   $8, R15, R19
	CSEL  EQ, R19, R15, R19
	RBIT  R20, R12
	EOR   R14, R13, R13
	CLZ   R12, R12
	RBIT  R13, R14
	ADD   $16, R15, R15
	CLZ   R14, R14
	CMP   $0, R20
	ADD   R12>>3, R19, R19
	ADD   R14>>3, R15, R15
	CSEL  EQ, R15, R19, R20
	CCMP  EQ, R13, $0, $0
	BEQ   {p}long""")
    else: e(f"""
	SUB   R1, R10, R14
	RBIT  R12, R15
	CLZ   R15, R15
	ADD   R15>>3, R14, R20
	CBZ   R12, {p}long""")
    if to: e(f"	B     {to}")
    L(f"""
{p}next:	// a long match at s+1?
	{f"AND   {mask}, R16, R16" if tags else ""}
	ADD   R1, R16, R16
	MOVD  1(R10), R13
	MOVD  (R16), R14
	EOR   R14, R13, R13
	CBNZW R13, {p}end
	ADD   $1, R10, R10
	MOVD  R16, R11
	MOVD  R13, R12""")
    if dense: L("""
	MOVD  8(R10), R13
	MOVD  8(R16), R20
	EOR   R13, R20, R20""")
    L(f"	B     {p}end")
    if tags:
        L(f"{p}none:	// the 4 bytes differ")
        nextposition2("R21", L)
        L("""
	MOVD  R21, R2
	B     search""")
    L(f"""
{p}long:
	ADD   ${24 if dense else 8}, R10, R19
	ADD   ${24 if dense else 8}, R11, R17
	B     long""")

# ---- enter positions of the match from R10 to R20 = E into the tables. Uses R2, R10-R13, R15, R16, R19, keeps R17
# long: start+1, E-2, then in pairs start+2 and (start+E)/2, start+4 and (start+E)/2+2 ... while the second one is below E-3
# short: start+2, E-1
def index(tags=True, e=e, after=""):
    def slot(r, d, table="R3"): return f"""
	UBFX  ${ub}, {r}, ${tb}, {d}
	ADD   {d}<<2, {table}, {d}"""
    def entry(r, pos): return f"	BFXIL $0, {pos}, ${k}, {r}" if tags else f"	MOVD  {pos}, {r}"
    p = "" if tags else "plain"
    e(f"""
	ADD   $1, R10, R11
	MOVD  (R1)(R11), R12
	LSR   $8, R12, R13
	MUL   R9, R12, R12
	MULW  R24, R13, R15
	MUL   R9, R13, R13
{slot("R12", "R16")}
	LSRW  ${32-sb}, R15, R15
{entry("R12", "R11")}
	ADD   R15<<2, R30, R15
	ADD   $1, R11, R11
	MOVW  R12, (R16)
{slot("R13", "R16")}
{entry("R13", "R11")}
	SUB   $2, R20, R19
	MOVW  R13, (R15)
	MOVD  (R1)(R19), R12
	ADD   $1, R19, R11
	LSR   $8, R12, R15
	MUL   R9, R12, R12
	MULW  R24, R15, R2
	MUL   R9, R15, R15
	LSRW  ${32-sb}, R2, R2
{entry("R15", "R11")}
	ADD   R2<<2, R30, R2
{slot("R12", "R11")}
	MOVW  R15, (R2)
{entry("R12", "R19")}
	ADD   R20, R10, R2
	MOVW  R12, (R11)
	LSR   $1, R2, R2
	SUB   $3, R20, R15
	CMP   R15, R2
	CSEL  LT, R16, R11, R16		// matches of less than 7 bytes: only E-2 once more
	CSEL  LT, R13, R12, R13
	CSEL  LT, R2, R19, R2
	MOVW  R13, (R16)
	MOVD  (R1)(R2), R12
	MUL   R9, R12, R12
{slot("R12", "R16")}
{entry("R12", "R2")}
	ADD   $2, R2, R2
	MOVW  R12, (R16)
	CMP   R15, R2
	BLT   {p}index
{p}indexed:{after}""")
    L(f"""
{p}index:
	ADD   $4, R10, R10
{p}indexloop:
	MOVD  (R1)(R10), R11
	MOVD  (R1)(R2), R12
	MUL   R9, R11, R11
	MUL   R9, R12, R12
{slot("R11", "R13")}
{slot("R12", "R16")}
{entry("R11", "R10")}
{entry("R12", "R2")}
	ADD   $2, R10, R10
	ADD   $2, R2, R2
	MOVW  R11, (R13)
	MOVW  R12, (R16)
	CMP   R15, R2
	BLT   {p}indexloop
	B     {p}indexed""")

def better():
    prologue((4 << tb) + (4 << sb))
    e(f"""
	MOVD  $(1+2), R2
	MOVD  ZR, R6
	MOVD  ${PRIME[4]}, R24
	ADD   ${4<<tb}, R3, R30
	B     search
nextsearch:
	ADD   $1, R2, R2
search:
	ADD   $(1<<{skip}), R4, R23
	CMP   R25, R23
	CSEL  GT, R25, R23, R23
	CMP   R23, R2
	BGE   general
dense:	// near the last match: one position after the other""")
    lookup2()
    e(f"""
{hit2}
	BLO   found
	ADD   $1, R2, R2
	CMP   R23, R2
	BLT   dense
general:	// the same far from the last match or near the end of src""")
    nextposition2("R23")
    e("""
	CMP   R5, R23
	BGE   remainder""")
    if plain: e("	CBZ   R26, plain")
    lookup2()
    e(f"""
{hit2}
	BLO   foundfar
	MOVD  R23, R2
	B     general""")
    if plain:
        e("plain:	// the same search without bits of the product in the table")
        lookup2(False)
        e("""
	CMPW  R12, R22
	CCMPW NE, R21, R22, $4
	BEQ   foundplain
	MOVD  R23, R2
	B     general""")
        choose("foundplain", False, "matched", False)
    choose("foundfar", False, "matched")
    choose("found", True, None)
    L("long:")
    extend("long", "matched")
    e(f"""
matched:	// the next search starts at R20, find its places in the tables first
	CMP   R5, R20
	BGE   atend
	MOVD  (R1)(R20), R22
atend1:
	MUL   R9, R22, R21
	MULW  R24, R22, R23
	UBFX  ${ub}, R21, ${tb}, R22
	LSRW  ${32-sb}, R23, R23
	{"MOVWU (R3)(R22<<2), R13		// fetches the cache line" if 4 << tb > 65536 else ""}
	{"MOVWU (R30)(R23<<2), R13" if 4 << sb >= 65536 else ""}
	ADD   R22<<2, R3, R22
	ADD   R23<<2, R30, R23""")
    L("""
atend:
	MOVD  (R1)(R5), R22
	B     atend1""")
    backward("m")
    e(f"""
	SUB   R11, R10, R11		// offset
	ADD   R4, R14, R10		// start of the match
	{"" if snappy else "SUB   R6, R11, R17"}""")
    if far: e(f"""
	SUB   R10, R20, R12
	LSR   $16, R11, R13
	CMP   $5, R12
	CCMP  LS, R13, $0, $4""")
    if far and not snappy: e("	CCMP  NE, R17, $0, $4")
    if far: e("	BNE   useless")
    e("""
	MOVD  R11, R6
	SUB   $1, R5, R13
	CMP   R13, R20
	BGE   last""")
    if plain: e("	CBZ   R26, plainenter")
    index()
    e(f"""
	MOVWU (R22), R10		// the entries for the next position, now that all others are written
	MOVWU (R23), R11
	MOVD  R20, R2
	AND   $~(1<<{k}-1), R21, R13
	ORR   R20, R13, R13
	MOVW  R13, (R22)
	MOVW  R13, (R23)
	MOVD  (R1)(R20), R22
	EORW  R10, R21, R12
	EORW  R11, R21, R21
emit:""")
    literalcheck()
    literals("m")
    e("""
	ADD   R4, R14, R13
	SUB   R13, R20, R13
	MOVD  R20, R4""")
    if not snappy: e("	CBZ   R17, repeat")
    copycode("m", "mcopied:", rest="repeat")
    e(f"""
{hit2}
	BHS   nextsearch
	CMP   R25, R2
	BLT   found
	B     foundfar
last:	// the search ends behind this match
	MOVD  R20, R2
	MOVD  $0xffffffff, R12
	MOVD  R12, R21
	B     emit""")
    if plain:
        L("plainenter:")
        index(False, L, """
	SUB   $1, R20, R2
	MOVD  ZR, R21
	B     emit""")
    if not snappy:
        e("repeat:")
        repeatcode("again", "	B     mcopied")
    if far:
        e("useless:	// the code would not be shorter than the bytes")
        nextposition2("R21")
        e("""
	ADD   $1, R21, R2
	B     search""")
    epilogue()

if isBetter: better()
else: fast()
print("\n".join(out + late))
