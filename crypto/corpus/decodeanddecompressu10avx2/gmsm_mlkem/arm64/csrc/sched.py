"""Modulo scheduler for loops over a fixed number of independent blocks.

The chain from load to store is much longer than the work of one block, and the
Kunpeng 920B looks only about 100 instructions ahead. So the loop is
software-pipelined: every pass starts one block and continues the older ones.

A block is written as GNU assembly with named values, {x} standing for a register
number, and [x1, #] for a pointer whose offset is given separately. Instructions
get start times against a model of the CPU: 4 vector operations per cycle, 2 of
them multiplications, 2 loads, 1 store, 5 instructions together. Then registers are
assigned to the circular lifetimes. clang encodes the result, which is always the same.
"""
import random, re, struct, subprocess, tempfile

LIMIT = dict(V=4, M=2, L=2, S=1, all=5)
USES = dict(V=("V", "all"), M=("M", "V", "all"), L=("L", "all"), S=("S", "all"))
MUL = ("mul", "mls", "sqdmulh", "sqrdmulh")
UPDATE = ("mls", "usra", "srsra", "sli")  # read their destination


class Block:
    def __init__(self):
        self.ops, self.groups, self.count = [], [], 0

    def new(self):
        self.count += 1
        return "v%d" % self.count

    def add(self, text, off=0, step=0):
        name = text.split()[0]
        v = re.findall(r"\{(\w+)\}", text)
        dst = 0 if name[:2] == "st" else 2 if name == "ldp" else 1
        self.ops.append(dict(
            text=text, name=name, off=off, step=step, w=set(v[:dst]),
            r=set(v[0 if name in UPDATE else dst:]), acc=v[0] if name in UPDATE else None,
            unit="M" if name in MUL else "L" if name[:2] == "ld" else "S" if name[:2] == "st" else "V"))

    def vec(self, name, kind, *src, imm=None):
        """d = name(src); a source that starts with # is the number of a constant register"""
        d = self.new()
        a = [d] + list(src)
        self.add(name + " " + ", ".join(("v%s" % x[1:] if x[0] == "#" else "v{%s}" % x) + "." + kind for x in a)
                 + ("" if imm is None else ", #%d" % imm))
        return d

    def update(self, name, kind, d, *src, imm=None):
        self.add(name + " " + ", ".join(("v%s" % x[1:] if x[0] == "#" else "v{%s}" % x) + "." + kind for x in (d,) + src)
                 + ("" if imm is None else ", #%d" % imm))
        return d

    def tbl2(self, a, b, index):
        """lookup in two vectors, which get neighbouring registers"""
        d = self.new()
        self.groups.append((a, b))
        self.add("tbl v{%s}.16b, { v{%s}.16b, v{%s}.16b }, v%s.16b" % (d, a, b, index[1:]))
        return d

    def tbl(self, table, index):
        d = self.new()
        f = lambda x: "v%s" % x[1:] if x[0] == "#" else "v{%s}" % x
        self.add("tbl v{%s}.16b, { %s.16b }, %s.16b" % (d, f(table), f(index)))
        return d

    def load(self, ptr, off, step):
        a, b = self.new(), self.new()
        self.add("ldp q{%s}, q{%s}, [%s, #]" % (a, b, ptr), off, step)
        return [a, b]

    def loadq(self, ptr, off, step):
        a = self.new()
        self.add("ldur q{%s}, [%s, #]" % (a, ptr), off, step)
        return a

    def storeq(self, a, ptr, off, step, after=False):
        """after: this store overwrites bytes of the preceding one"""
        self.add("stur q{%s}, [%s, #]" % (a, ptr), off, step)
        self.ops[-1]["after"] = after

    def store(self, a, b, ptr, off, step):
        self.add("stp q{%s}, q{%s}, [%s, #]" % (a, b, ptr), off, step)


def latency(a, b, x):
    if a["unit"] == "L":
        return 6
    if a["unit"] == "M":  # results move slowly between the multipliers and the other units
        return 3 if b["unit"] == "M" else 5
    return 3 if b["unit"] == "M" and x != b["acc"] else 2


def dependencies(ops):
    deps = []
    for j, b in enumerate(ops):
        d = {}
        for i, a in enumerate(ops[:j]):
            for x in a["w"] & b["r"]:
                d[i] = max(d.get(i, 0), latency(a, b, x))
            if a["r"] & b["w"]:
                d.setdefault(i, 0)
        if b.get("after"):
            d[max(i for i in range(j) if ops[i]["unit"] == "S")] = 1
        deps.append(d)
    return deps


def modulo(ops, deps, ii, rng):
    n = len(ops)
    users = [[(j, deps[j][i]) for j in range(n) if i in deps[j]] for i in range(n)]
    height = [0] * n
    for i in reversed(range(n)):
        height[i] = max([height[j] + l for j, l in users[i]], default=0)
    use, t = {}, [None] * n

    def room(i, at):
        return all(use.get((at % ii, u), 0) < LIMIT[u] for u in USES[ops[i]["unit"]])

    def take(i, at, k=1):
        for u in USES[ops[i]["unit"]]:
            use[at % ii, u] = use.get((at % ii, u), 0) + k

    order = sorted(range(n), key=lambda i: (-height[i] + rng.random() * 3, i))
    left = set(range(n))
    while left:
        i = next(i for i in order if i in left and not any(j in left for j in deps[i]))
        at = max([t[j] + l for j, l in deps[i].items()], default=rng.randrange(ii))
        for _ in range(ii):
            if room(i, at):
                break
            at += 1
        else:
            return None
        t[i] = at
        take(i, at)
        left.remove(i)
    for _ in range(3):  # as late as possible: short lifetimes
        for i in reversed(range(n)):
            if not users[i]:
                continue
            last = min(t[j] - l for j, l in users[i])
            take(i, t[i], -1)
            t[i] = next(at for at in range(last, t[i] - 1, -1) if at == t[i] or room(i, at))
            take(i, t[i])
    low = min(t)
    return [x - low for x in t]


def allocate(ops, groups, registers, rng):
    life, n = {}, len(ops)
    for o in ops:
        p = o["stage"] * n + o["pos"]
        for v in sorted(o["r"] | o["w"]):  # a set of strings has another order in every run
            lo, hi = life.get(v, (p, p))
            life[v] = min(lo, p), max(hi, p)
    if any(hi - lo >= n for lo, hi in life.values()):
        return None
    slots = {v: {p % n for p in range(lo, hi)} for v, (lo, hi) in life.items()}
    grouped = {v for g in groups for v in g}
    single = sorted((v for v in life if v not in grouped), key=lambda v: (-len(slots[v]) + rng.random() * 6, v))
    taken, reg = {r: set() for r in registers}, {}
    for g in list(groups) + [(v,) for v in single]:
        fit = [r for r in registers if all(r + k in taken and not slots[v] & taken[r + k] for k, v in enumerate(g))]
        if not fit:
            return None
        r = max(fit, key=lambda r: (len(taken[r]), -r))
        for k, v in enumerate(g):
            taken[r + k] |= slots[v]
            reg[v] = r + k
    return reg


def compile_block(block, registers, ii):
    """Raises the interval until a schedule with enough registers is found."""
    deps = dependencies(block.ops)
    while True:
        rng, best = random.Random(1), None
        for _ in range(400):
            t = modulo(block.ops, deps, ii, rng)
            if not t or best and max(t) // ii >= best[0]:
                continue
            ops = sorted((dict(o, stage=x // ii, slot=x % ii, line=i) for i, (o, x) in enumerate(zip(block.ops, t))),
                         key=lambda o: (o["slot"], -o["stage"], o["line"]))
            for i, o in enumerate(ops):
                o["pos"] = i
            reg = allocate(ops, block.groups, registers, rng)
            if reg:
                best = max(t) // ii, ops, reg
        if best:
            return best[0] + 1, best[1], best[2], ii
        ii += 1


def encode(lines):
    """Lines that start with a tab, a newline or a label are Go assembly, the others become a WORD."""
    arm = [l for l in lines if l[0].islower() and not l.endswith(":")]
    with tempfile.TemporaryDirectory() as d:
        with open(d + "/t.s", "w") as f:
            f.write("\n".join(arm) + "\n")
        subprocess.check_call(["clang", "--target=aarch64-linux-gnu", "-c", d + "/t.s", "-o", d + "/t.o"])
        b = open(d + "/t.o", "rb").read()
    shoff, shnum = struct.unpack_from("<Q", b, 0x28)[0], struct.unpack_from("<H", b, 0x3C)[0]
    for i in range(shnum):
        _, _, flags, _, off, size = struct.unpack_from("<IIQQQQ", b, shoff + 64 * i)
        if flags & 4 and size:
            assert size == 4 * len(arm)
            words = iter(struct.unpack_from("<%dI" % len(arm), b, off))
            return ["\tWORD $0x%08x // %s" % (next(words), l) if l[0].islower() and not l.endswith(":") else l for l in lines]


def pipeline(block, blocks, pointers, registers, ii):
    """The loop over all blocks. pointers maps x registers to their step per block.
    blocks is their number or, for a variable number, the least one; then R8 must hold
    the number."""
    stages, ops, reg, ii = compile_block(block, registers, ii)
    least = int(str(blocks).lstrip(">"))

    def text(o, blocks_ahead):
        s = re.sub(r"\{(\w+)\}", lambda m: str(reg[m[1]]), o["text"])
        return s.replace("#]", "#%d]" % (o["off"] + blocks_ahead * o["step"]))

    if stages >= least:  # too few blocks for a loop: written out completely
        assert blocks == least
        out = ["\t// %d blocks, every %d modelled cycles" % (blocks, ii)]
        for p in range(blocks + stages - 1):
            out += [text(o, p - o["stage"]) for o in ops if 0 <= p - o["stage"] < blocks]
        return out + ["\tRET"]

    advance = lambda k: ["\tADD $%d, %s, %s" % (k * s, p.replace("x", "R"), p.replace("x", "R")) for p, s in pointers.items()]
    out = ["\t// %s blocks, %d stages of %d modelled cycles" % (blocks, stages, ii)]
    out += ["\tMOVD $%d, R8" % (blocks - stages + 1) if blocks == least else "\tSUB $%d, R8, R8" % (stages - 1)]
    for p in range(stages - 1):
        out += ["\n\t// start block %d" % p] + [text(o, p - o["stage"]) for o in ops if o["stage"] <= p]
    if stages > 1:
        out += advance(stages - 1)
    out += ["\n\tPCALIGN $64\nloop:"] + [text(o, -o["stage"]) for o in ops]
    out += advance(1) + ["\tSUBS $1, R8, R8", "\tBNE loop"]
    for p in range(1, stages):
        out += ["\n\t// finish block %d" % (blocks - stages + p) if blocks == least else "\n\t// finish the block before the last %d" % (stages - 1 - p)] + [text(o, p - 1 - o["stage"]) for o in ops if o["stage"] >= p]
    return out + ["\tRET"]
