"""Generates the four-way Keccak-f[1600] permutation.

    python3 gen.py <function> interleaved | table | separate  [schedule]

States 0 and 1 are permuted together in the two halves of the vector
registers. At the same time the integer registers permute state 2 and then
state 3, two rounds for every vector round. round.txt holds the loop body: the
order of the instructions, their registers and what is kept on the stack. A
random search over a model of the pipelines found it.

In the integer rounds most rotations of the rho step are not executed. A lane
is stored rotated by a known amount, and the next logical operation rotates it
with its shifted operand. Line "q" of round.txt lists the rotations of the 25
lanes and 5 column parities between two rounds."""
import os
import sys

RC = [
    0x0000000000000001, 0x0000000000008082, 0x800000000000808A, 0x8000000080008000,
    0x000000000000808B, 0x0000000080000001, 0x8000000080008081, 0x8000000000008009,
    0x000000000000008A, 0x0000000000000088, 0x0000000080008009, 0x000000008000000A,
    0x000000008000808B, 0x800000000000008B, 0x8000000000008089, 0x8000000000008003,
    0x8000000000008002, 0x8000000000000080, 0x000000000000800A, 0x800000008000000A,
    0x8000000080008081, 0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
]
NEON, INT = 0, 1        # numbers of the two instruction streams
R = [f"R{i}" for i in range(27) if i not in (18, 26)]       # R0 is a pointer outside of the loop
R = R[1:]               # registers of the integer lanes
PI, PV = "R0", "R26"    # next round constant of the integer and of the vector rounds
B = lambda r: f"V{r}.B16"
D = lambda r: f"V{r}.D2"


def read(name):
    """Returns the loop body, the rotations and the places of the values between two rounds."""
    ops, rot, place = [], None, {}
    for line in open(name):
        kind, *f = line.split()
        if kind == "#":
            continue
        f = [int(x) for x in f]
        if kind == "q":
            rot = f
        elif kind == "init":        # stream, value, register, slot; values: 0-24 lanes, 25-29 parities
            place[f[0], f[1]] = f[2], f[3]
        else:                       # stream, destination, sources, constant
            ops.append((kind, f[0], f[1], f[2:-1], f[-1]))
    return ops, rot, place


def slots(ops, stream, first, size):
    s = {}
    for o in ops:
        if o[0] == "st" and o[1] == stream:
            s.setdefault(o[4], first + size * len(s))
    return s


def neon(kind, d, s, n, slot):
    return {
        "rc": lambda: f"VLD1R.P 8({PV}), [{D(d)}]",
        "add": lambda: f"VADD {D(s[0])}, {D(s[0])}, {D(d)}",
        "shl": lambda: f"VSHL ${n}, {D(s[0])}, {D(d)}",
        "sri": lambda: f"VSRI ${n}, {D(s[1])}, {D(d)}",
        "eor": lambda: f"VEOR {B(s[1])}, {B(s[0])}, {B(d)}",
        "bic": lambda: f"WORD $0x{0x4e601c00 | s[1] << 16 | s[0] << 5 | d:08x} // bic v{d}.16b, v{s[0]}.16b, v{s[1]}.16b",
        "rax1": lambda: f"VRAX1 {D(s[1])}, {D(s[0])}, {D(d)}",
        "xar": lambda: f"VXAR ${n}, {D(s[1])}, {D(s[0])}, {D(d)}",
        "bcax": lambda: f"VBCAX {B(s[2])}, {B(s[1])}, {B(s[0])}, {B(d)}",
        "eor3": lambda: f"VEOR3 {B(s[2])}, {B(s[1])}, {B(s[0])}, {B(d)}",
        "mov": lambda: f"VORR {B(s[0])}, {B(s[0])}, {B(d)}",
        "ld": lambda: f"FMOVQ {slot[n]}(RSP), F{d}",
        "st": lambda: f"FMOVQ F{s[0]}, {slot[n]}(RSP)",
    }[kind]()


def integer(kind, d, s, n, slot, end):
    shift = f"@>{n}" if n else ""
    return {
        "eor": lambda: f"EOR {R[s[1]]}{shift}, {R[s[0]]}, {R[d]}",
        "bic": lambda: f"BIC {R[s[1]]}{shift}, {R[s[0]]}, {R[d]}",
        "ror": lambda: f"ROR ${n}, {R[s[0]]}, {R[d]}",
        "ld": lambda: f"MOVD {slot[n]}(RSP), {R[d]}",
        "st": lambda: f"MOVD {R[s[0]]}, {slot[n]}(RSP)",
        "peek": lambda: f"MOVD {end}(RSP), {R[d]}",
    }[kind]()


def columns(place, stream):
    """Columns with values on the stack first, while many registers are still free."""
    return sorted(range(5), key=lambda x: sum((place[stream, v][0] < 0) * w for v, w in [(x + 5 * y, -1) for y in range(5)] + [(25 + x, -5)]))


def load(place, stream, nreg, get, eor, put, finish):
    """Loads 25 lanes, computes the column parities and puts everything into its place."""
    done = set()
    for x in columns(place, stream):
        lanes = [x + 5 * y for y in range(5)]
        need = {place[stream, v][0] for v in (*lanes, 25 + x)}
        tmp = [r for r in range(nreg) if r not in done | need]
        c = place[stream, 25 + x][0]
        c = tmp.pop() if c < 0 else c
        lanes.sort(key=lambda v: place[stream, v][0] >= 0)
        reg = {}
        for i, v in enumerate(lanes):
            r, slot = place[stream, v]
            reg[v] = tmp.pop() if r < 0 else r
            get(v, reg[v])
            if i:
                eor(reg[v], reg[lanes[0]] if i == 1 else c, c)
            for u in ([] if i == 0 else lanes[:2] if i == 1 else [v]):
                finish(u, reg[u])
                if place[stream, u][1] >= 0:
                    put(reg[u], place[stream, u][1])
                if place[stream, u][0] < 0:
                    tmp.append(reg[u])
        finish(25 + x, c)
        if place[stream, 25 + x][1] >= 0:
            put(c, place[stream, 25 + x][1])
        done |= need - {-1}


def main():
    name, form = sys.argv[1:3]
    ops, rot, place = read(sys.argv[3] if len(sys.argv) > 3 else os.path.join(os.path.dirname(os.path.abspath(__file__)), "round.txt"))
    out = []
    e = lambda s: out.append("\t" + s if s else "")
    vs = slots(ops, NEON, 16, 16)
    top = 16 + 16 * len(vs)
    end, cur, nxt = top, top + 8, top + 16
    rs = slots(ops, INT, top + 24, 8)
    frame = top + 24 + 8 * len(rs)
    frame += (8 - frame) % 16
    args, sig = {
        "interleaved": (8, "state *State4"),
        "table": (17, "state *uint64, rc *[24]uint64, turbo bool"),
        "separate": (32, "a0, a1, a2, a3 *[200]byte"),
    }[form]

    # The vector registers take states 0 and 1.
    if form == "separate":
        e("MOVD a0+0(FP), R0")
        e("MOVD a1+8(FP), R1")

        def get(v, r):
            e(f"FMOVD {8 * v}(R0), F{r}")
            e(f"ADD ${8 * v}, R1, R3")
            e(f"VLD1 (R3), V{r}.D[1]")
    else:
        e("MOVD state+0(FP), R0")
        get = lambda v, r: e(f"FMOVQ {32 * v}(R0), F{r}")
    load(place, NEON, 32, get, lambda a, b, d: e(neon("eor", d, [b, a], 0, vs)),
         lambda r, s: e(f"FMOVQ F{r}, {vs[s]}(RSP)"), lambda v, r: None)

    # Round constants. The integer rounds stop at their end.
    e("")
    if form == "table":
        e(f"MOVD rc+8(FP), {PV}")
        e(f"ADD $192, {PV}, R1")
        e("MOVBU turbo+16(FP), R2")
        e(f"ADD $96, {PV}, R3")
        e("CMP $0, R2")
        e(f"CSEL NE, R3, {PV}, {PV}")
    else:
        e(f"MOVD $roundConstants<>(SB), {PV}")
        e(f"ADD $192, {PV}, R1")
    e(f"MOVD R1, {end}(RSP)")
    if form == "separate":
        e("MOVD a2+16(FP), R0")
        e("MOVD a3+24(FP), R1")
    else:
        e("ADD $24, R0, R1")
        e("ADD $16, R0")
    e(f"MOVD R1, {nxt}(RSP)")
    e(f"MOVD R0, {cur}(RSP)")

    # The integer registers take state 2 or 3.
    stride = 8 if form == "separate" else 32
    out.append("\nstate:")

    def finish(v, r):
        if rot[v]:
            e(f"ROR ${64 - rot[v]}, {R[r]}, {R[r]}")
    load(place, INT, len(R), lambda v, r: e(f"MOVD {stride * v}(R0), {R[r]}"),
         lambda a, b, d: e(f"EOR {R[a]}, {R[b]}, {R[d]}"),
         lambda r, s: e(f"MOVD {R[r]}, {rs[s]}(RSP)"), finish)
    if form == "table":
        free = next(r for r in range(len(R)) if r not in {place[INT, v][0] for v in range(30)})
        e(f"MOVD rc+8(FP), {PI}")
        e(f"MOVBU turbo+16(FP), {R[free]}")
        e(f"CBZ {R[free]}, loop")
        e(f"ADD $96, {PI}")
    else:
        e(f"MOVD $roundConstants<>(SB), {PI}")

    out.append("\nloop:")
    peek = None
    for kind, stream, d, s, n in ops:
        if kind == "loop":
            e(f"SUB {PI}, {R[peek]}, {R[peek]}")
            e(f"CBNZ {R[peek]}, loop")
        elif stream == NEON:
            e(neon(kind, d, s, n, vs))
        elif kind == "rc":
            e(f"MOVD.P 8({PI}), {R[d]}")
        else:
            if kind == "peek":
                peek = d
            e(integer(kind, d, s, n, rs, end))

    e("")
    e(f"MOVD {cur}(RSP), R0")
    live = {place[INT, v][0] for v in range(25)}
    free = [r for r in range(len(R)) if r not in live]
    if form == "separate":
        # State 3 may be state 2 and must then still find its input there.
        t = R[free[-1]]
        e(f"MOVD {nxt}(RSP), {t}")
        e(f"CMP {t}, R0")
        e("BEQ next")
    for v in sorted(range(25), key=lambda v: place[INT, v][0] < 0):
        r, s = place[INT, v]
        if r < 0:
            r = free[-1]
            e(f"MOVD {rs[s]}(RSP), {R[r]}")
        if rot[v]:
            e(f"ROR ${rot[v]}, {R[r]}, {R[r]}")
        e(f"MOVD {R[r]}, {stride * v}(R0)")
        free.append(r)
    out.append("\nnext:")
    e(f"MOVD {nxt}(RSP), R0")
    e(f"MOVD R0, {cur}(RSP)")
    e(f"MOVD ZR, {nxt}(RSP)")
    e("CBNZ R0, state")
    # The vector states.
    e("")
    live = {place[NEON, v][0] for v in range(25)}
    t = next(r for r in range(32) if r not in live)
    if form == "separate":
        e("MOVD a0+0(FP), R0")
        e("MOVD a1+8(FP), R1")
    else:
        e("MOVD state+0(FP), R0")
    for v in range(25):
        r, s = place[NEON, v]
        if r < 0:
            r = t
            e(f"FMOVQ {vs[s]}(RSP), F{r}")
        if form == "separate":
            e(f"FMOVD F{r}, {8 * v}(R0)")
            e(f"VST1.P V{r}.D[1], 8(R1)")
        else:
            e(f"FMOVQ F{r}, {32 * v}(R0)")
    e("RET")
    if form != "table":
        out.append("")
        for i, k in enumerate(RC):
            out.append(f"DATA roundConstants<>+{8 * i}(SB)/8, $0x{k:016x}")
        out.append("GLOBL roundConstants<>(SB), NOPTR|RODATA, $192")

    print("// Code generated by csrc/gen.py. DO NOT EDIT.\n")
    print('#include "textflag.h"\n')
    print(f"// func {name}({sig})")
    print(f"TEXT ·{name}(SB), NOSPLIT, ${frame}-{args}")
    print("\n".join(out))


main()
