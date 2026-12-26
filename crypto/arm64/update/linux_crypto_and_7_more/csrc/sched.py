"""Writes csrc/loop.h: python3 csrc/sched.py > csrc/loop.h (takes a few minutes).

The loop of the Poly1305 kernel for 128 bytes per pass. The products of the first
four blocks do not depend on earlier results; they are computed one pass ahead,
while the sums of the current pass are being reduced. The order of the
instructions comes from simulated annealing (always with the same result) against
a model of the Kunpeng 920B: 4 vector operations per cycle, 2 of them
multiplications, 2 loads, a small reordering window. Then registers are assigned.

K0 = r^4 limbs 0-3, K1 = 5 * r^4 limbs 1-4, K2 and K3 the same for r^8, K4 = limbs 4."""
import math
import random
import sys

FIXED = {"K0": 0, "K1": 1, "K2": 2, "K3": 3, "K4": 4, "mask": 5}
HOME = {f"h{i}": 6 + i for i in range(5)}
HOME.update({f"d{i}{s}": 16 + 2 * i + (s == "h") for i in range(5) for s in "lh"})
POOL = [r for r in range(6, 32)]


class Code:
    def __init__(self):
        self.ops = []               # text, written names, read names, accumulator, unit
        self.version = {}

    def op(self, text, dst, *src, acc=False, unit="V"):
        """{0} is dst, {1}... are the sources. acc: dst is read and written."""
        name = lambda x: x if x in FIXED else f"{x}.{self.version.get(x, 0)}"
        reads = [name(x) for x in src]
        if acc:
            write = name(dst)
        else:
            self.version[dst] = self.version.get(dst, -1) + 1
            write = name(dst)
        self.ops.append((text, write, reads, acc, unit))

    def products(self, d, a, power, first):
        for i in range(5):
            for c in range(5):
                j = c - i
                reg, lane = ((f"K{power}", j) if j < 4 else ("K4", power // 2)) if j >= 0 else (f"K{power+1}", j + 4)
                for s in "lh":
                    two = "2" if s == "h" else ""
                    t = "4s" if two else "2s"
                    new = first and i == 0
                    self.op(f"{'umull' if new else 'umlal'}{two} {{0}}.2d, {{1}}.{t}, {{2}}.s[{lane}]",
                            f"{d}{c}{s}", f"{a}{i}", reg, acc=not new, unit="M")

    def split(self, t, l, offset):
        """Loads 64 bytes and makes the limbs of four blocks."""
        for i in (0, 2):
            self.ops.append((f"ldp q{{0}}, q{{3}}, [%[m], #{offset+16*i}]", f"{t}{i}.0", [], False, "L", f"{t}{i+1}.0"))
            self.version[f"{t}{i}"] = self.version[f"{t}{i+1}"] = 0
        a, b, c, d = (f"{t}{i}" for i in range(4))
        for k in "12":
            self.op(f"trn{k} {{0}}.4s, {{1}}.4s, {{2}}.4s", f"{t}p{k}", a, b)
            self.op(f"trn{k} {{0}}.4s, {{1}}.4s, {{2}}.4s", f"{t}q{k}", c, d)
        for w, k in ((0, "1"), (1, "2"), (2, "1"), (3, "2")):
            self.op(f"zip{1+w//2} {{0}}.2d, {{1}}.2d, {{2}}.2d", f"{t}w{w}", f"{t}p{k}", f"{t}q{k}")
        clear = "bic {0}.4s, #252, lsl #24"
        for i, right, left in ((1, 26, 6), (2, 20, 12), (3, 14, 18)):
            self.op(f"ushr {{0}}.4s, {{1}}.4s, #{right}", f"{l}{i}", f"{t}w{i-1}")
            self.op(f"sli {{0}}.4s, {{1}}.4s, #{left}", f"{l}{i}", f"{t}w{i}", acc=True)
            self.op(clear, f"{l}{i}", acc=True)
        self.op("ushr {0}.4s, {1}.4s, #8", f"{l}4", f"{t}w3")
        self.op("orr {0}.4s, #1, lsl #24", f"{l}4", acc=True)
        self.op(clear, f"{t}w0", acc=True)       # limbs 0

    def reduce(self):
        AND = "and {0}.16b, {1}.16b, {2}.16b"

        def carry(a, b, clear=True):
            for s in "lh":
                if (a, b) == (4, 0):
                    self.op("ushr {0}.2d, {1}.2d, #26", f"t{s}", f"d4{s}")
                    self.op("add {0}.2d, {1}.2d, {2}.2d", f"d0{s}", f"d0{s}", f"t{s}")
                    self.op("shl {0}.2d, {1}.2d, #2", f"t{s}", f"t{s}")
                    self.op("add {0}.2d, {1}.2d, {2}.2d", f"d0{s}", f"d0{s}", f"t{s}")
                else:
                    self.op("usra {0}.2d, {1}.2d, #26", f"d{b}{s}", f"d{a}{s}", acc=True)
                if clear:
                    self.op(AND, f"d{a}{s}", f"d{a}{s}", "mask")
        carry(0, 1), carry(3, 4), carry(1, 2), carry(4, 0), carry(2, 3, False), carry(0, 1, False), carry(3, 4, False)
        for i in range(5):
            self.op("uzp1 {0}.4s, {1}.4s, {2}.4s", f"h{i}", f"d{i}l", f"d{i}h")
            if i in (0, 2, 3):
                self.op("bic {0}.4s, #252, lsl #24", f"h{i}", acc=True)

    def absorb(self):
        for i in range(5):
            self.op("add {0}.4s, {1}.4s, {2}.4s", f"h{i}", f"h{i}", f"b{i}" if i else "Bw0")


def analyse(ops, carried):
    """deps[i] = [(j, latency, distance)]; carried maps the names at the start to those at the end."""
    writer, readers, deps = {}, {}, [[] for _ in ops]

    def delay(a, b, x):
        if ops[a][4] == "L":
            return 6
        frm, to = ops[a][4] == "M", ops[b][4] == "M"
        l = 3 if frm else 2
        if frm and to:
            return l - (ops[b][3] and ops[b][1] == x)
        return l + 2 * (frm and not to) + (to and not frm)
    def written(o):
        return [o[1]] + list(o[5:])
    for i, o in enumerate(ops):
        for x in o[2] + ([o[1]] if o[3] else []):
            if x in writer:
                deps[i].append((writer[x], delay(writer[x], i, x), 0))
        for x in written(o):
            for j in readers.get(x, []):
                if j != i:
                    deps[i].append((j, 0, 0))
            writer[x], readers[x] = i, []
        for x in o[2]:
            if x not in FIXED:
                readers.setdefault(x, []).append(i)
    seen = set()
    for i, o in enumerate(ops):
        for x in o[2] + ([o[1]] if o[3] else []):
            if x in carried and x not in seen:
                w = writer[carried[x]]
                lat = delay(w, i, carried[x]) - (1 if o[3] and o[1] == x and ops[w][4] == "M" else 0)
                deps[i].append((w, max(lat, 2), 1))
            if o[3] and o[1] == x:
                seen.add(x)
    return deps


PASSES = 5


def cycles(ops, deps, seq):
    start, use, ring, n, floor = [None] * PASSES, {}, [0] * 24, 0, 0
    ends = []
    for p in range(PASSES):
        cur = start[p] = [0] * len(ops)
        last = 0
        for i in seq:
            r = ring[n % 24]
            if r > floor:
                floor = r
            at = max(floor, n // 5)
            for j, lat, dist in deps[i]:
                if dist == 0:
                    t = cur[j] + lat
                elif p:
                    t = start[p - 1][j] + lat
                else:
                    continue
                if t > at:
                    at = t
            u = ops[i][4]
            while True:
                v, m, l = use.get(at, (0, 0, 0))
                if u == "L":
                    if l < 2:
                        use[at] = v, m, l + 1
                        break
                elif v < 4 and (u == "V" or m < 2):
                    use[at] = v + 1, m + (u == "M"), l
                    break
                at += 1
            cur[i] = at
            ring[n % 24] = at
            n += 1
            if at > last:
                last = at
        ends.append(last)
    return (ends[-1] - ends[1]) / (PASSES - 2)


def spans(ops, seq, carried):
    """name -> [born, last use]; names at the start are born at -1, those at the end live to len(seq)"""
    life = {x: [-1, -1] for x in carried}
    for t, i in enumerate(seq):
        o = ops[i]
        for x in [o[1]] + list(o[5:]):
            life.setdefault(x, [t, t])[1] = t
        for x in o[2]:
            if x not in FIXED:
                life[x][1] = t
    for x in carried.values():
        life[x][1] = len(seq)
    return life


def pressure(ops, seq, carried):
    life = spans(ops, seq, carried)
    n = len(seq)
    change = [0] * (n + 2)
    for a, b in life.values():
        change[a + 1] += 1
        change[b + 1] -= 1
    live = excess = 0
    for c in change[:n + 1]:
        live += c
        excess += max(0, live - len(POOL) + 1)
    moves = sum(life[y][0] < life[x][1] for x, y in carried.items())
    return excess, moves


def allocate(ops, seq, carried_in, out):
    """carried_in: names with a register at the start; out: names that need one at the end."""
    life = spans(ops, seq, {**{x: x for x in carried_in}})
    for x in out:
        life[x][1] = len(seq)
    for x in carried_in:
        if x not in out:
            life[x][1] = max([t for t, i in enumerate(seq) if x in ops[i][2] or x == ops[i][1]], default=-1)
    reg = {**FIXED, **{x: HOME[x.split(".")[0]] for x in carried_in}}
    free = set(POOL) - {reg[x] for x in carried_in}
    goal = {x: HOME[x.split(".")[0]] for x in out}
    need = {goal[x]: life[x][0] for x in out if life[x][0] >= 0}
    lines, moves = [], []
    for t, i in enumerate(seq):
        o = ops[i]
        text = o[0]
        for x in set(o[2]) | {o[1]}:
            if x in reg and x not in FIXED and life[x][1] == t:
                free.add(reg[x])
        for x in [o[1]] + list(o[5:]):
            if x in reg:
                continue
            r = goal.get(x)
            if r not in free:
                if not free:
                    return None
                r = min(free, key=lambda r: (need.get(r, 1 << 30) <= life[x][1], need.get(r, 1 << 30) if need.get(r, 1 << 30) > life[x][1] else -need[r], r))
            reg[x] = r
            free.discard(r)
            if life[x][1] == t:
                free.add(r)
        names = [reg[o[1]]] + [reg[x] for x in o[2]]
        if o[4] == "L":
            text = text.replace("{3}", str(reg[o[5]])).replace("{0}", str(names[0]))
        else:
            text = text.format(*(f"v{r}" for r in names))
        lines.append(text)
    todo = {goal[x]: reg[x] for x in out if goal[x] != reg[x]}      # target: source
    while todo:
        k = next((k for k in todo if k not in todo.values()), None)
        if k is None:
            return None
        lines.append(f"mov v{k}.16b, v{todo.pop(k)}.16b")
        moves.append(k)
    return lines, len(moves)


def anneal(ops, deps, carried, steps, seed):
    rng = random.Random(seed)
    n = len(ops)
    follow = [[] for _ in ops]
    before = [[] for _ in ops]
    for i, d in enumerate(deps):
        for j, _, dist in d:
            if not dist:
                before[i].append(j)
                follow[j].append(i)

    def score(seq):
        e, m = pressure(ops, seq, carried)
        return cycles(ops, deps, seq) + 0.3 * e + 0.25 * m
    seq = list(range(n))
    val = score(seq)
    best = val, seq
    for k in range(steps):
        temp = 3 * 0.02 ** (k / steps)
        a = rng.randrange(n)
        i = seq[a]
        lo = max((seq.index(j) for j in before[i]), default=-1) + 1
        hi = min((seq.index(j) for j in follow[i]), default=n) - 1
        span = rng.choice((4, 16, 64, n))
        b = rng.randint(max(lo, a - span), min(hi, a + span))
        if a == b:
            continue
        new = seq[:a] + seq[a + 1:]
        new.insert(b, i)
        v = score(new)
        if v <= val or rng.random() < math.exp((val - v) / temp):
            seq, val = new, v
            if v < best[0]:
                best = v, seq
    return best


def emit(name, lines):
    print(f"#define {name} \\")
    print("\n".join(f'  "{l}\\n" \\' for l in lines))
    print()


def main():
    c = Code()
    c.version = {x: 0 for x in HOME}
    c.products("d", "h", 2, False)
    h_end = len(c.ops)
    c.split("A", "a", 64)
    c.ops = [tuple(o) for o in c.ops]
    c.reduce()
    c.split("B", "b", 0)
    c.absorb()
    names_d = [x for x in HOME if x[0] == "d"]
    old_d = {x: c.version[x] for x in names_d}
    # the products of the next pass
    for x in names_d:
        c.version[x] = 100
    k = len(c.ops)
    c.version["a0"] = 0
    c.products("d", "a", 0, True)
    ops = [(o[0], o[1], ["Aw0.0" if x == "a0.0" else x for x in o[2]], *o[3:]) for o in c.ops]
    carried = {x + ".0": f"{x}.{c.version[x]}" for x in HOME}
    deps = analyse(ops, carried)
    steps = int(sys.argv[1]) if len(sys.argv) > 1 else 40000
    v, seq = anneal(ops, deps, carried, steps, int(sys.argv[2]) if len(sys.argv) > 2 else 1)
    got = allocate(ops, seq, list(carried), list(carried.values()))
    print("score", v, "cycles", cycles(ops, deps, seq), "pressure", pressure(ops, seq, carried), "moves", got and got[1], "ops", len(ops), file=sys.stderr)
    print("/* Code generated by csrc/sched.py. DO NOT EDIT. */")
    emit("POLY_LOOP", got[0])

    c = Code()                                      # before the loop: d = a * r^4
    c.version = {x: 0 for x in HOME if x[0] == "h"}
    c.split("A", "a", 0)
    c.version["a0"] = 0
    c.products("d", "a", 0, True)
    ops = [(o[0], o[1], ["Aw0.0" if x == "a0.0" else x for x in o[2]], *o[3:]) for o in c.ops]
    hs = [f"h{i}.0" for i in range(5)]
    got = allocate(ops, list(range(len(ops))), hs, hs + [f"{x}.{c.version[x]}" for x in names_d])
    emit("POLY_FIRST", got[0])

    c = Code()                                      # after the loop: like the loop without a
    c.version = {x: 0 for x in HOME}
    c.products("d", "h", 2, False)
    c.reduce()
    c.split("B", "b", 0)
    c.absorb()
    got = allocate(c.ops, list(range(len(c.ops))), [x + ".0" for x in HOME], [f"h{i}.{c.version[f'h{i}']}" for i in range(5)])
    emit("POLY_LAST", got[0])


main()
