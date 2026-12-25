#!/usr/bin/env python3
"""Writes MultiSum64Uint*_arm64.s: XXH64 (seed 0) of many keys of W bytes.

usage: gen.py W [vectors scalars shifted interval [name]]

The scalar multiplier (two products per cycle) and the SVE multiplier are separate
units, so every pass of the main loop hashes some vectors of keys with SVE and the
keys in front of them in general registers. One key takes about three times as long
as one pass, therefore the loop is software-pipelined (modulo scheduling): a pass
finishes older blocks while it starts a new one. clang encodes the instructions.
"""
import random, re, struct, subprocess, sys, tempfile

P1, P2, P3, P4, P5 = (0x9E3779B185EBCA87, 0xC2B2AE3D27D4EB4F, 0x165667B19E3779F9,
                      0x85EBCA77C2B2AE63, 0x27D4EB2F165667C5)
W = int(sys.argv[1])
# vectors and scalar keys per pass, shifted EORs per scalar key, cycles per pass
TUNED = {2: (2, 6, 1, 28), 4: (2, 8, 1, 26), 8: (2, 8, 1, 30), 16: (1, 4, 1, 26)}
UV, US, SHIFTED, II = map(int, sys.argv[2:6]) if len(sys.argv) > 2 else TUNED[W]
NAME = sys.argv[6] if len(sys.argv) > 6 else "MultiSum64Uint%d" % (8 * W)
KEY = {2: "uint16", 4: "uint32", 8: "uint64", 16: "[16]byte"}[W]
FIXED = "x0 h of the scalar keys, x1 keys left, x2 scalar keys, x9 h of the vectors, x10 vector keys, x11 and x12 steps, x13 keys per pass"
XFREE = ["x%d" % i for i in (14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 8)]

XC, ZC = {}, {}  # constants: x3 and up, z31 and down


def xc(v):
    return "x%d" % XC.setdefault(v % 2**64, 3 + len(XC))


def zc(v):
    return "z%d.d" % ZC.setdefault(v % 2**64, 31 - len(ZC))


class Chain:
    """Instructions that belong together. {name} is a register variable, {name:w} its
    32-bit form. A variable that is written again without being read stays the same."""

    count = 0

    def __init__(self, kind):
        Chain.count += 1
        self.kind, self.ops, self.n = kind + str(Chain.count), [], 0

    def new(self):
        self.n += 1
        return "%s_%d" % (self.kind, self.n)

    def op(self, unit, lat, text, writes, ptr=None):
        used = set(re.findall(r"\{(\w+)(?::w)?\}", text))
        self.ops.append(dict(unit=unit, lat=lat, text=text, w=set(writes), r=used, ptr=ptr))

    # general registers
    def x3(self, fmt, *a, unit="A", lat=1):
        d = self.new()
        self.op(unit, lat, fmt.format(*(["{%s}" % d] + [x if x[0] == "x" else "{%s}" % x for x in a])), [d])
        return d

    def xmul(self, a, c):
        return self.x3("mul {}, {}, {}", a, xc(c), unit="M", lat=3)

    def xrolmul(self, a, k, c, add=0):
        a = self.x3("ror {}, {}, #%d" % (64 - k), a)
        return self.x3("madd {}, {}, {}, {}", a, xc(c), xc(add), unit="M", lat=3) if add else self.xmul(a, c)

    def xxor(self, a, b):
        return self.x3("eor {}, {}, {}", a, b)

    def xfold(self, a):
        for i, (k, c) in enumerate(((33, P2), (29, P3), (32, 0))):
            if i < SHIFTED:
                a = self.x3("eor {0}, {1}, {1}, lsr #%d" % k, a, unit="M", lat=2)
            else:
                a = self.xxor(a, self.x3("lsr {}, {}, #%d" % k, a))
            if c:
                a = self.xmul(a, c)
        return a

    # vectors: multiplications overwrite their first operand
    def zmul(self, a, c):
        self.op("Z", 5, "mul {%s}.d, p0/m, {%s}.d, %s" % (a, a, zc(c)), [a])

    def zrolmul(self, a, k, c, add=0):
        """rol(a, k) * c + add. The two parts of a rotation do not overlap, so it is
        a*(c << k) + (a >> (64-k))*c + add, fewer instructions than shift, shift, or, multiply."""
        t = self.new()
        self.op("V", 2, "lsr {%s}.d, {%s}.d, #%d" % (t, a, 64 - k), [t])
        if add:
            self.op("Z", 5, "mad {%s}.d, p0/m, %s, %s" % (a, zc(c << k), zc(add)), [a])
        else:
            self.zmul(a, c << k)
        self.op("Z", 5, "mla {%s}.d, p0/m, {%s}.d, %s" % (a, t, zc(c)), [a])
        return a

    def z3(self, text, *a):
        d = self.new()
        self.op("V", 2, text.format(*(["{%s}.d" % d] + [x if x[0] == "z" else "{%s}.d" % x for x in a])), [d])
        return d

    def zxor(self, a, b):
        return self.z3("eor {}, {}, {}", a, b)


def scalar_pair(i, post=False):
    """Keys i and i+1, or a single key with post-incremented pointers."""
    c = Chain("A")
    n = 1 if post else 2
    a, b = [c.new() for _ in range(n)], [None] * n
    if W == 2:
        for j in range(n):
            b[j] = c.new()
            c.op("L", 4, "ldrb {%s:w}, [x2, #%d]" % (b[j], 2 * (i + j) + 1), [b[j]], "x2")
            c.op("L", 4, "ldrb {%s:w}, [x2%s" % (a[j], "], #2" if post else ", #%d]" % (2 * (i + j))), [a[j]], "x2")
    elif W == 16:
        for j in range(n):
            b[j] = c.new()
            c.op("L", 4, "ldp {%s}, {%s}, [x2%s" % (a[j], b[j], "], #16" if post else ", #%d]" % (16 * (i + j))), [a[j], b[j]], "x2")
    elif post:
        c.op("L", 4, "ldr {%s%s}, [x2], #%d" % (a[0], ":w" if W == 4 else "", W), a, "x2")
    else:
        f = "{%s:w}" if W == 4 else "{%s}"
        c.op("L", 4, "ldp %s, %s, [x2, #%d]" % (f % a[0], f % a[1], W * i), a, "x2")
    for j in range(n):
        x, y = a[j], b[j]
        if W == 2:
            y = c.xmul(y, P5)
            x = c.xrolmul(c.xxor(c.xmul(x, P5), xc(P5 + W)), 11, P1)
            x = c.xrolmul(c.xxor(x, y), 11, P1)
        if W == 4:
            x = c.xrolmul(c.xxor(c.xmul(x, P1), xc(P5 + W)), 23, P2, P3)
        if W >= 8:
            x = c.xxor(c.xrolmul(c.xmul(x, P2), 31, P1), xc(P5 + W))
            x = c.xrolmul(x, 27, P1, P4)
        if W == 16:
            y = c.xrolmul(c.xmul(y, P2), 31, P1)
            x = c.xrolmul(c.xxor(x, y), 27, P1, P4)
        a[j] = c.xfold(x)
    if post:
        c.op("S", 1, "str {%s}, [x0], #8" % a[0], [], "x0")
    else:
        c.op("S", 1, "stp {%s}, {%s}, [x0, #%d]" % (a[0], a[1], 8 * i), [], "x0")
    return c.ops


def vector(i):
    c = Chain("Z")
    a = c.new()
    addr = "[x10, #%d, mul vl]"
    if W == 2:
        c.op("L", 6, "ld1h {{%s}.d}, p0/z, %s" % (a, addr % i), [a], "x10")
        b, a = c.z3("lsr {}, {}, #8", a), c.new()
        c.ops[-1]["r"], first = c.ops[-1]["r"], c.ops[0]["w"]
        c.op("V", 2, "and {%s}.d, {%s}.d, #0xff" % (next(iter(first)), next(iter(first))), first)
        a = next(iter(first))
        c.zmul(a, P5)
        c.zmul(b, P5)
        a = c.zxor(a, zc(P5 + W))
        a = c.zrolmul(a, 11, P1)
        a = c.zxor(a, b)
        a = c.zrolmul(a, 11, P1)
    if W == 4:
        c.op("L", 6, "ld1w {{%s}.d}, p0/z, %s" % (a, addr % i), [a], "x10")
        c.zmul(a, P1)
        a = c.zxor(a, zc(P5 + W))
        a = c.zrolmul(a, 23, P2, P3)
    if W == 8:
        c.op("L", 6, "ldr {%s}, %s" % (a, addr % i), [a], "x10")
        c.zmul(a, P2)
        a = c.zrolmul(a, 31, P1)
    if W == 16:
        b = c.new()
        c.op("L", 6, "ldr {%s}, %s" % (a, addr % (2 * i)), [a], "x10")
        c.op("L", 6, "ldr {%s}, %s" % (b, addr % (2 * i + 1)), [b], "x10")
        a, b = c.z3("uzp1 {}, {}, {}", a, b), c.z3("uzp2 {}, {}, {}", a, b)
        c.zmul(a, P2)
        c.zmul(b, P2)
        a = c.zrolmul(a, 31, P1)
        b = c.zrolmul(b, 31, P1)
    if W >= 8:
        a = c.zxor(a, zc(P5 + W))
        a = c.zrolmul(a, 27, P1, P4)
    if W == 16:
        a = c.zxor(a, b)
        a = c.zrolmul(a, 27, P1, P4)
    for k, m in ((33, P2), (29, P3), (32, 0)):
        a = c.zxor(a, c.z3("lsr {}, {}, #%d" % k, a))
        if m:
            c.zmul(a, m)
    c.op("S", 1, "str {%s}, [x9, #%d, mul vl]" % (a, i), [], "x9")
    return c.ops


LIMIT = dict(Z=1, V=2, M=2, A=4, L=2, S=1, all=6)
USES = dict(Z=("Z", "V", "all"), V=("V", "all"), M=("M", "A", "all"), A=("A", "all"), L=("L", "all"), S=("S", "all"))


def dependencies(ops):
    deps = [[] for _ in ops]
    for j, b in enumerate(ops):
        for i, a in enumerate(ops[:j]):
            if a["w"] & (b["r"] | b["w"]):
                deps[j].append((i, a["lat"]))
            elif a["r"] & b["w"]:
                deps[j].append((i, 0))
    return deps


def modulo(chains, ii, rng):
    """Start times of all instructions for one pass per ii cycles, or None. All
    instructions that use the same pointer have to be in the same stage."""
    table, stage, result = {}, {}, []
    for ops in chains:
        deps, best = dependencies(ops), None
        starts = list(range(ii)) if ii < 400 else [0]  # 400: a pass that is not pipelined
        rng.shuffle(starts)
        for start in starts:
            use, t = dict(table), []
            for j, o in enumerate(ops):
                at = max([start] + [t[i] + lat for i, lat in deps[j]])
                if o["ptr"] in stage:
                    at = max(at, stage[o["ptr"]] * ii)
                for _ in range(ii):
                    if all(use.get((at % ii, u), 0) < LIMIT[u] for u in USES[o["unit"]]):
                        break
                    at += 1
                else:
                    return None
                for u in USES[o["unit"]]:
                    use[at % ii, u] = use.get((at % ii, u), 0) + 1
                t.append(at)
            for j in reversed(range(len(ops))):  # as late as possible: short lifetimes
                o, last = ops[j], [t[k] - lat for k in range(j + 1, len(ops)) for i, lat in deps[k] if i == j]
                if not last or ii >= 400:
                    continue
                for at in range(min(last), t[j], -1):
                    if o["ptr"] and at // ii != t[j] // ii:
                        continue
                    if all(use.get((at % ii, u), 0) - (at % ii == t[j] % ii) < LIMIT[u] for u in USES[o["unit"]]):
                        for u in USES[o["unit"]]:
                            use[t[j] % ii, u] -= 1
                            use[at % ii, u] = use.get((at % ii, u), 0) + 1
                        t[j] = at
                        break
            st = {}
            ok = all(st.setdefault(o["ptr"], stage.get(o["ptr"], x // ii)) == x // ii for o, x in zip(ops, t) if o["ptr"])
            cost = t[-1] - min(t)
            if ok and st.get("x2", 0) == 0 and st.get("x10", 0) == 0 and (best is None or cost < best[0]):
                best = cost, t, use, st
        if best is None:
            return None
        _, t, table, st = best
        stage.update(st)
        result.append(t)
    return result, stage


def allocate(ops, ii, rng):
    """Gives every variable a register that is free during its circular lifetime."""
    life = {}
    for o in ops:  # sorted by time, pos is the place in the pass
        for v in sorted(o["r"] | o["w"]):
            p = o["stage"] * len(ops) + o["pos"]
            lo, hi = life.get(v, (p, p))
            life[v] = min(lo, p), max(hi, p)
    n = len(ops)
    if ii >= 400:
        names = sorted(life, key=lambda v: life[v][0])
    else:
        names = sorted(life, key=lambda v: (life[v][0] - life[v][1], rng.random()))
    taken, reg = {}, {}
    for v in names:
        lo, hi = life[v]
        if hi - lo >= n:
            return None
        slots = {p % n for p in range(lo, hi)}  # the last reader and a new writer may share
        pool = XFREE if v[0] == "A" else ["z%d" % i for i in range(32 - len(ZC))]
        for r in sorted(pool, key=lambda r: -len(taken.get(r, ()))):
            if not slots & taken.get(r, set()):
                taken.setdefault(r, set()).update(slots)
                reg[v] = r
                break
        else:
            return None
    return reg


def compile_loop(chains, ii):
    """Returns the passes (instructions with their stage) and the stage of each pointer."""
    rng = random.Random(1)
    for attempt in range(60):
        r = modulo(chains, ii, rng)
        if not r:
            continue
        ops = [dict(o, t=t) for c, times in zip(chains, r[0]) for o, t in zip(c, times)]
        ops.sort(key=lambda o: (o["t"] % ii, -o["t"]))
        for i, o in enumerate(ops):
            o["pos"], o["stage"] = i, o["t"] // ii
        reg = allocate(ops, ii, rng)
        if not reg:
            continue
        for o in ops:
            o["text"] = re.sub(r"\{(\w+):w\}", lambda m: "w" + reg[m[1]][1:], o["text"])
            o["text"] = re.sub(r"\{(\w+)\}", lambda m: reg[m[1]], o["text"])
        return ops, r[1]
    raise SystemExit("no schedule with %d cycles" % ii)


def encode(lines):
    """Go assembly passes through, everything else becomes a WORD."""
    arm = [l for l in lines if l[0] != "\t"]
    with tempfile.TemporaryDirectory() as d:
        with open(d + "/t.s", "w") as f:
            f.write(".arch armv8.2-a+sve\n" + "\n".join(arm) + "\n")
        subprocess.check_call(["clang", "--target=aarch64-linux-gnu", "-c", d + "/t.s", "-o", d + "/t.o"])
        b = open(d + "/t.o", "rb").read()
    shoff, shnum = struct.unpack_from("<Q", b, 0x28)[0], struct.unpack_from("<H", b, 0x3c)[0]
    for i in range(shnum):
        _, _, flags, _, off, size = struct.unpack_from("<IIQQQQ", b, shoff + 64 * i)
        if flags & 4 and size:
            words = iter(struct.unpack_from("<%dI" % (size // 4), b, off))
            return [l if l[0] == "\t" else "\tWORD $0x%08x // %s" % (next(words), l) for l in lines]


STEP = dict(x0="R11", x9="R11", x2="R12", x10="R12")


def emit_pass(ops, stage, want, last=None):
    """The instructions of the wanted stages. Vector pointers are not used after stage last."""
    lines = [o["text"] for o in ops if want(o["stage"])]
    return lines + ["\tADD %s, %s, %s" % (STEP[p], p.upper().replace("X", "R"), p.upper().replace("X", "R"))
                    for p in ("x0", "x2", "x9", "x10")
                    if want(stage[p]) and not (p in ("x9", "x10") and stage[p] == last)]


chains = [vector(i) for i in range(UV)] + [scalar_pair(i) for i in range(0, US, 2)]
piped, pstage = compile_loop(chains, II)
stages = max(o["stage"] for o in piped) + 1
single, sstage = compile_loop(chains, 400)
SHIFTED = 3  # fewer instructions, nothing else competes for the multipliers
tail, _ = compile_loop([scalar_pair(0, post=True)], 400)

out = ["""// Code generated by csrc/gen.py; DO NOT EDIT.

#include "textflag.h"

// %s.
// %d vectors and %d scalar keys per pass, %d stages of %d modelled cycles.

// func %s(h []uint64, v []%s) int
TEXT ·%s(SB), NOSPLIT, $0-56
	MOVD h_base+0(FP), R0
	MOVD h_len+8(FP), R1
	MOVD v_base+24(FP), R2
	MOVD v_len+32(FP), R9
	CMP  R9, R1
	CSEL GT, R9, R1, R1
	MOVD R1, ret+48(FP)""" % (FIXED, UV, US, stages, II, NAME, KEY, NAME)]
body = ["\tMOVD $0x%016x, R%d" % (v, n) for v, n in XC.items()]
body += ["cntd x11%s" % ("" if UV == 1 else ", all, mul #%d" % UV), "\tADD $%d, R11, R13" % US]
body += ["\tSUBS R13, R1, R1", "\tBLT tail", "ptrue p0.d"]
for v, n in ZC.items():
    body += ["mov z%d.d, x%d" % (n, XC[v])] if v in XC else ["\tMOVD $0x%016x, R14" % v, "mov z%d.d, x14" % n]
body += ["\tADD $%d, R0, R9" % (8 * US), "\tADD $%d, R2, R10" % (W * US), "\tLSL $3, R13, R11", "\tLSL $%d, R13, R12" % (W.bit_length() - 1)]
body += ["\tSUB  R13, R1, R1"] * (stages - 1) + ["\tTBNZ $63, R1, few"]
for p in range(stages - 1):
    body += ["\n\t// start block %d" % p] + emit_pass(piped, pstage, lambda s: s <= p)
body += ["\n\tPCALIGN $64\nloop:"] + emit_pass(piped, pstage, lambda s: True) + ["\tSUBS R13, R1, R1", "\tBGE loop"]
for p in range(1, stages):
    body += ["\n\t// finish block %d" % p] + emit_pass(piped, pstage, lambda s: s >= p, last=p)
body += ["\tB tail", "\nfew:"] + ["\tADD  R13, R1, R1"] * (stages - 1) + ["\n\tPCALIGN $64\nsingle:"] + emit_pass(single, sstage, lambda s: True, last=0 if stages == 2 else None)
body += ["\tSUBS R13, R1, R1"] + ["\tBGE single"] * (stages > 2)  # with two stages there is only one block
body += ["\ntail:\n\tADDS R13, R1, R1", "\tBEQ done", "\n\tPCALIGN $16\none:"] + [o["text"] for o in tail]
body += ["\tSUBS $1, R1, R1", "\tBNE one", "\ndone:\n\tRET"]
# lines that start with a newline or a label are Go assembly as well
body = [l if l[0] != "\n" else "\t\n" + l for l in body]
print("\n".join(out + encode(body)).replace("\t\n\n", "\n"))
