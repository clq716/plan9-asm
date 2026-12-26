#!/usr/bin/env python3
"""BlaMka permutation of an Argon2 block: python3 csrc/gen.py > blamkaNEON_arm64.s

The block is permuted by 8 independent rows, then by 8 independent columns. One
permutation P has long dependency chains (about 114 cycles) and would leave most
of the CPU idle, so each half of the work is computed as follows:

  * 5 of the 8 P run in NEON registers, all at the same time;
  * the other 3 run one after the other in general registers, in parallel with
    the vector code. The two do not compete for execution units.

This program writes the operations of the 8 P as a dependency graph (Gen), puts
them into the order in which a simple model of the CPU would execute them
(schedule), and assigns registers, spilling to the value's own place in the
block, which is unused while the value is being worked on (alloc)."""

NEON_P = 5          # P per half that use NEON; the other 3 use general registers
STAGGER = 10        # head start of each NEON P over the next one, in cycles
PAIR_WINDOW = 16    # distance over which loads and stores are merged into pairs

MUL = {"umlal", "umlal2"}
MULPIPE = MUL | {"xar"}     # these share the two multiplier pipelines
SCALAR = {"sld", "sst", "smull", "sadd", "sadd2", "seor", "sror"}
NEVER = 1 << 30


class Op:
    """d = kind(src); slot is the home of d in the block, n a rotation or offset.
    A tied operation overwrites the register of src[0]."""

    def __init__(self, d, kind, src, p, slot, tied, n):
        self.d, self.kind, self.src, self.p = d, kind, tuple(src), p
        self.slot, self.tied, self.n = slot, tied, n
        self.scalar = kind in SCALAR


class Gen:
    def __init__(self):
        self.ops = []

    def op(self, kind, src, p, slot=None, tied=False, n=0):
        self.ops.append(Op(len(self.ops), kind, src, p, slot, tied, n))
        return len(self.ops) - 1

    def slot(self, v):
        return self.ops[v].slot

    def scalar_p(self, p, home):
        v = [self.op("sld", (), p, o, n=o) for o in home]

        def f(a, b):  # a += b + 2 * lo32(a) * lo32(b)
            m = self.op("smull", (v[a], v[b]), p)
            x = self.op("sadd", (v[a], v[b]), p, home[a])
            v[a] = self.op("sadd2", (x, m), p, home[a])

        def rot(d, a, r):  # d = (d ^ a) >>> r
            e = self.op("seor", (v[d], v[a]), p, home[d])
            v[d] = self.op("sror", (e,), p, home[d], n=r)

        for k in (0, 1):  # columns, diagonals
            quads = [(i, 4 + (i + k) % 4, 8 + (i + 2 * k) % 4, 12 + (i + 3 * k) % 4) for i in range(4)]
            for r1, r2 in ((32, 24), (16, 63)):
                for a, b, c, d in quads:
                    f(a, b)
                    rot(d, a, r1)
                    f(c, d)
                    rot(b, c, r2)
        for x, o in zip(v, home):
            self.op("sst", (x,), p, o, n=o)

    # A, B, C, D below are pairs of vectors: the four a's of a step and so on.

    def f(self, p, A, B, lb=None):  # A += B + 2 * lo32(A) * lo32(B)
        la = self.op("uzp1", A, p)
        if lb is None:
            lb = self.op("uzp1", B, p)
        home = [self.slot(a) for a in A]
        A = [self.op("add", (A[i], B[i]), p, home[i]) for i in (0, 1)]
        for _ in (0, 1):
            A = [self.op(("umlal", "umlal2")[i], (A[i], la, lb), p, home[i], tied=True) for i in (0, 1)]
        return A

    def rot(self, p, D, A, r):  # D = (D ^ A) >>> r
        return [self.op("xar", (d, a), p, self.slot(d), n=r) for d, a in zip(D, A)]

    def g(self, p, A, B, C, D):
        A = self.f(p, A, B)
        # Rotation by 32: lo32 of the result is hi32 of the XOR, so the next
        # product does not wait for the rotation.
        e = [self.op("eor", (d, a), p, self.slot(d)) for d, a in zip(D, A)]
        lo = self.op("uzp2", e, p)
        D = [self.op("rev64", (x,), p, self.slot(x)) for x in e]
        C = self.f(p, C, D, lo)
        B = self.rot(p, B, C, 24)
        A = self.f(p, A, B)
        D = self.rot(p, D, A, 16)
        C = self.f(p, C, D)
        B = self.rot(p, B, C, 63)
        return A, B, C, D

    def neon_p(self, p, home):
        def ext(a, b, o):  # (a[1], b[0])
            return self.op("ext", (a, b), p, home[o])

        v = [self.op("ld", (), p, o, n=o) for o in home]
        A, B, C, D = self.g(p, v[0:2], v[2:4], v[4:6], v[6:8])
        # Diagonals. B was computed last and is needed first, so B stays and the
        # others move: A by one word, C by one word the other way, D by two.
        A = [ext(A[1], A[0], 0), ext(A[0], A[1], 1)]
        C = [ext(C[0], C[1], 4), ext(C[1], C[0], 5)]
        A, B, C, D = self.g(p, A, B, C, D[::-1])
        A = [ext(A[0], A[1], 0), ext(A[1], A[0], 1)]
        C = [ext(C[1], C[0], 4), ext(C[0], C[1], 5)]
        for x, o in zip(A + B + C + D[::-1], home):
            self.op("st", (x,), p, o, n=o)


def latency(a, b, k):
    """Cycles from the start of a to the start of b, which has a's result as operand k."""
    if a.scalar:
        return {"sld": 4, "smull": 3, "sadd2": 2}.get(a.kind, 1)
    if a.kind == "ld":
        return 6
    if a.kind in MULPIPE:
        if b.tied and k == 0:
            return 2    # accumulator
        return (2 if a.kind == "xar" else 3) + (b.kind not in MULPIPE)
    return 4 if b.kind in MULPIPE else 2


def schedule(ops):
    uses = [[] for _ in ops]
    for o in ops:
        for k, x in enumerate(o.src):
            uses[x].append((o.d, latency(ops[x], o, k)))
    height = [0] * len(ops)     # length of the longest path to the end
    for o in reversed(ops):
        height[o.d] = max((height[d] + l for d, l in uses[o.d]), default=0)
    missing = [len(o.src) for o in ops]
    left = {}
    for o in ops:
        left[o.p] = left.get(o.p, 0) + 1
    active = set(range(NEON_P + 1))     # all NEON P, but one scalar P at a time
    ready = [0] * len(ops)
    avail = {o.d for o in ops if not o.src}
    key = {o.d: (not o.scalar, STAGGER * o.p - height[o.d], o.d) for o in ops}
    order, cycle = [], 0
    while len(order) < len(ops):
        total = loads = stores = alu = mul = vec = vmul = vxar = 0
        for i in sorted((i for i in avail if ready[i] <= cycle and ops[i].p in active), key=key.get):
            o = ops[i]
            if total == 6:
                break
            if o.kind in ("ld", "sld"):
                if loads == 2:
                    continue
                loads += 1
            elif o.kind in ("st", "sst"):
                if stores == 1:
                    continue
                stores += 1
            elif o.scalar:
                w = 2 if o.kind == "sadd2" else 1   # a shifted operand costs two slots
                if alu + w > 4 or (o.kind == "smull" and mul == 2):
                    continue
                alu += w
                mul += o.kind == "smull"
            else:
                if vec == 4:
                    continue
                if o.kind in MULPIPE:
                    if vmul == 2 or (o.kind == "xar" and vxar):
                        continue
                    vmul += 1
                    vxar += o.kind == "xar"
                vec += 1
            total += 1
            avail.discard(i)
            order.append(o)
            for d, l in uses[i]:
                missing[d] -= 1
                ready[d] = max(ready[d], cycle + l)
                if not missing[d]:
                    avail.add(d)
            left[o.p] -= 1
            if o.scalar and not left[o.p]:
                active.add(o.p + 1)
        cycle += 1
    return order


def alloc(order):
    """Returns (kind, destination, sources, n, scalar) with real registers."""
    pos = {}
    for i, o in enumerate(order):
        for x in o.src:
            pos.setdefault(x, []).append(i)
    ops = {o.d: o for o in order}
    reg = {}            # value -> register
    saved = set()       # values that have been in memory
    holds = {}          # slot -> the value in it
    free = {False: list(range(31, -1, -1)), True: [r for r in range(26, 0, -1) if r != 18]}
    out = []

    def next_use(x, i):
        return next((p for p in pos.get(x, ()) if p >= i), NEVER)

    def slot_free(x, i):
        y = holds.get(ops[x].slot, x)
        return y == x or y in reg or next_use(y, i) == NEVER

    def get(scalar, i, keep):
        if free[scalar]:
            return free[scalar].pop()
        # Spill the value that is needed last.
        x = max((x for x in reg if ops[x].scalar == scalar and x not in keep and ops[x].slot is not None and slot_free(x, i)),
                key=lambda x: (next_use(x, i), x in saved))
        if x not in saved:
            out.append(("st", reg[x], (), ops[x].slot, scalar))
            saved.add(x)
            holds[ops[x].slot] = x
        return reg.pop(x)

    for i, o in enumerate(order):
        s = o.scalar
        if o.kind in ("ld", "sld"):
            saved.add(o.d)
            holds[o.n] = o.d
            if s:       # vectors are loaded when they are first used
                reg[o.d] = get(s, i, ())
                out.append(("ld", reg[o.d], (), o.n, s))
            continue
        for x in o.src:
            if x not in reg:
                assert x in saved and holds[ops[x].slot] == x
                reg[x] = get(s, i, o.src)
                out.append(("ld", reg[x], (), ops[x].slot, s))
        r = tuple(reg[x] for x in o.src)
        dead = [x for x in dict.fromkeys(o.src) if next_use(x, i + 1) == NEVER]
        if o.kind in ("st", "sst"):
            out.append(("st", r[0], (), o.n, s))
            holds[o.n] = o.src[0]
            if dead:
                free[s].append(reg.pop(o.src[0]))
            continue
        if o.tied:
            assert o.src[0] in dead
            reg[o.d] = reg.pop(o.src[0])
            dead.remove(o.src[0])
        for x in dead:
            free[s].append(reg.pop(x))
        if not o.tied:
            reg[o.d] = get(s, i + 1, o.src)
        out.append((o.kind, reg[o.d], r, o.n, s))
    return out


def pair(out):
    """Merges loads and stores of neighbouring slots into LDP and STP."""
    out = list(out)
    for i, a in enumerate(out):
        if not a or a[0] not in ("ld", "st"):
            continue
        size = 8 if a[4] else 16
        for j in range(i + 1, min(len(out), i + PAIR_WINDOW)):
            b = out[j]
            if not b or b[4] != a[4] or b[0] != a[0] or abs(b[3] - a[3]) != size or b[1] == a[1]:
                continue
            lo, hi = (a, b) if a[3] < b[3] else (b, a)
            if lo[3] % 16 or lo[3] > 1008:
                continue
            m = (a[0] + "p", lo[1], (hi[1],), lo[3], a[4])
            between = [x for x in out[i + 1:j] if x]
            if a[0] == "ld":    # b moves up to a
                if all(not (x[4] == b[4] and (x[1] == b[1] or b[1] in x[2]))
                       and not (x[0] in ("st", "stp") and abs(x[3] - b[3]) <= 16) for x in between):
                    out[i], out[j] = m, None
                    break
            else:               # a moves down to b
                if all(not (x[4] == a[4] and x[1] == a[1] and x[0] != "st")
                       and not (x[0] in ("ld", "ldp") and abs(x[3] - a[3]) <= 16) for x in between):
                    out[i], out[j] = None, m
                    break
    return [x for x in out if x]


def text(o):
    kind, d, r, n, scalar = o
    F, R, STP, LDP, MOV = ("R", "R", "STP", "LDP", "MOVD") if scalar else ("F", "V", "FSTPQ", "FLDPQ", "FMOVQ")
    if kind == "ld":
        return f"{MOV} {n}(R0), {F}{d}"
    if kind == "st":
        return f"{MOV} {F}{d}, {n}(R0)"
    if kind == "ldp":
        return f"{LDP} {n}(R0), ({F}{d}, {F}{r[0]})"
    if kind == "stp":
        return f"{STP} ({F}{d}, {F}{r[0]}), {n}(R0)"
    if kind in MUL:     # not known to the Go assembler
        q, t = (1, "4s") if kind == "umlal2" else (0, "2s")
        return f"WORD ${0x2ea08000 | q << 30 | r[2] << 16 | r[1] << 5 | d:#010x} // {kind} v{d}.2d, v{r[1]}.{t}, v{r[2]}.{t}"
    x, y = r[0], r[-1]
    return {
        "smull": f"UMULL R{y}, R{x}, R{d}",
        "sadd": f"ADD R{y}, R{x}, R{d}",
        "sadd2": f"ADD R{y}<<1, R{x}, R{d}",
        "seor": f"EOR R{y}, R{x}, R{d}",
        "sror": f"ROR ${n}, R{x}, R{d}",
        "add": f"VADD V{y}.D2, V{x}.D2, V{d}.D2",
        "eor": f"VEOR V{y}.B16, V{x}.B16, V{d}.B16",
        "uzp1": f"VUZP1 V{y}.S4, V{x}.S4, V{d}.S4",
        "uzp2": f"VUZP2 V{y}.S4, V{x}.S4, V{d}.S4",
        "xar": f"VXAR ${n}, V{y}.D2, V{x}.D2, V{d}.D2",
        "ext": f"VEXT $8, V{y}.B16, V{x}.B16, V{d}.B16",
        "rev64": f"VREV64 V{x}.S4, V{d}.S4",
    }[kind]


print("""// Code generated by csrc/gen.py. DO NOT EDIT.

#include "textflag.h"

// func blamkaNEON(b *block)
TEXT ·blamkaNEON(SB), NOSPLIT, $0-8
	MOVD b+0(FP), R0""")
for half in ("rows", "columns"):
    g = Gen()
    for i in range(8):
        if half == "rows":
            home = [128 * i + 8 * j for j in range(16)]
        else:
            home = [128 * (j // 2) + 16 * i + 8 * (j % 2) for j in range(16)]
        if i < NEON_P:
            g.neon_p(i, home[::2])
        else:
            g.scalar_p(i, home)
    print(f"\n\t// {half}")
    for o in pair(alloc(schedule(g.ops))):
        print("\t" + text(o))
print("\tRET")
