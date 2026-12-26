"""Turns a dependency graph of NEON operations into Go assembly.

A generator describes its computation with Graph.op, which returns the number
of the new value. emit puts the operations into the order in which a simple
model of the CPU would execute them (schedule), assigns registers and spills to
the home of each value (alloc), and merges loads and stores of neighbouring
addresses (pair).

An address is a pair (base register, offset). Only values with a home can be
spilled. Several versions of one variable may share a home; the allocator then
takes care that they do not overwrite each other. A value made by "ld" can be
loaded again from its address and is never stored."""

NEVER = 1 << 30
EARLY = 16              # a neighbour is spilled too if it is not used for this many operations
PAIR_WINDOW = 24        # distance over which loads and stores are merged into pairs
SM3 = {"sm3partw1", "sm3partw2", "sm3ss1", "sm3tt1a", "sm3tt1b", "sm3tt2a", "sm3tt2b"}
ONE_PIPE = SM3 | {"eor3"}
TIED = {"sri", "usra", "bsl", "bit", "bif"} | SM3 - {"sm3ss1"}      # overwrite their first operand


class Op:
    def __init__(self, d, kind, src, home, n, group, after):
        self.d, self.kind, self.src, self.home, self.n, self.group = d, kind, tuple(src), home, n, group
        self.after = after      # operations that must come first, although their results are not used


class Graph:
    def __init__(self):
        self.ops = []
        self.group = 0
        self.loads = {}

    def op(self, kind, *src, home=None, n=0, after=()):
        self.ops.append(Op(len(self.ops), kind, src, home, n, self.group, after))
        return len(self.ops) - 1

    def ld(self, base, off):
        if (base, off) not in self.loads:
            self.loads[base, off] = self.op("ld", home=(base, off))
        return self.loads[base, off]

    def rol(self, x, n, home=None):
        t = self.op("shl", x, n=n)
        return self.op("sri", t, x, n=32 - n, home=home)


LATENCY = {"usra": 3, "eor3": 4}     # all others 2


def latency(a):
    return LATENCY.get(a.kind, 2)


def schedule(ops, pace, lead):
    """List scheduling. The operations of group g should run between the cycles
    pace[g][0] and pace[g][1]: each gets a target cycle from the length of the
    path behind it, the lowest target goes first, and no operation starts more
    than lead cycles before its target. Loads cost nothing here, because alloc
    puts them where the value is first used."""
    uses = [[] for _ in ops]
    for o in ops:
        for x in o.src:
            uses[x].append((o.d, latency(ops[x])))
        for x in o.after:
            uses[x].append((o.d, 0))
    height = [0] * len(ops)
    longest = {}
    for o in reversed(ops):
        height[o.d] = max((height[d] + l for d, l in uses[o.d]), default=0)
        longest[o.group] = max(longest.get(o.group, 0), height[o.d])
    target = {}
    for o in ops:
        first, last = pace[o.group]
        target[o.d] = first + (longest[o.group] - height[o.d]) * (last - first) / max(longest[o.group], 1), o.d
    missing = [sum(ops[x].kind != "ld" for x in (*o.src, *o.after)) for o in ops]
    ready = [0] * len(ops)
    order, cycle = [o for o in ops if o.kind == "ld"], 0
    avail = {o.d for o in ops if o.kind != "ld" and not missing[o.d]}
    while len(order) < len(ops):
        total = vec = one = 0
        for i in sorted((i for i in avail if ready[i] <= cycle and target[i][0] <= cycle + lead), key=target.get):
            o = ops[i]
            if total == 6:
                break
            if o.kind == "st":
                pass
            elif vec == 4 or o.kind in ONE_PIPE and one:
                continue
            else:
                one += o.kind in ONE_PIPE
                vec += 1
            total += 1
            avail.discard(i)
            order.append(o)
            for d, l in uses[i]:
                missing[d] -= 1
                ready[d] = max(ready[d], cycle + l)
                if not missing[d]:
                    avail.add(d)
        cycle += 1
    return order, cycle


def alloc(order, results=(), regs=range(32), pool=()):
    """Returns the instructions (kind, destination, sources, n or address) with
    real registers, and the registers of the results. An "in" operation stands
    for a value that is in register n, not one of regs, all the time. Values
    without a home are spilled to an address from pool."""
    pos = {}
    for i, o in enumerate(order):
        for x in o.src:
            pos.setdefault(x, []).append(i)
    for x in results:
        pos.setdefault(x, []).append(NEVER - 1)
    ops = {o.d: o for o in order}
    reg = {}            # value -> register
    saved = set()       # values that have been in memory
    holds = {}          # home -> the value in it
    free = list(reversed(regs))
    out = []

    def next_use(x, i):
        return next((p for p in pos.get(x, ()) if p >= i), NEVER)

    def home_free(x, i):
        if ops[x].home is None:
            return bool(pool)
        y = holds.get(ops[x].home, x)
        return y == x or y in reg or next_use(y, i) == NEVER

    def get(i, keep):
        if free:
            return free.pop()
        # Spill the value that is needed last.
        x = max((x for x in reg if x not in keep and home_free(x, i)),
                key=lambda x: (next_use(x, i), x in saved))
        if x not in saved:
            if ops[x].home is None:
                ops[x].home = next(a for a in pool if a not in holds or next_use(holds[a], i) == NEVER)
            save(x)
            # Store the neighbour as well, if it is not needed soon.
            base, off = ops[x].home
            for y in list(reg):
                if (y not in saved and ops[y].home == (base, off ^ 16) and y not in keep and home_free(y, i)
                        and next_use(y, i) > i + EARLY):
                    save(y)
                    free.append(reg.pop(y))
        return reg.pop(x)

    def save(x):
        out.append(("st", reg[x], (), ops[x].home))
        saved.add(x)
        holds[ops[x].home] = x

    def fetch(x, i, keep):
        if x not in reg:
            assert x in saved and holds[ops[x].home] == x
            reg[x] = get(i, keep)
            out.append(("ld", reg[x], (), ops[x].home))

    for i, o in enumerate(order):
        if o.kind == "ld":      # loaded when it is first used
            saved.add(o.d)
            holds[o.home] = o.d
            continue
        if o.kind == "in":
            reg[o.d] = o.n
            pos.setdefault(o.d, []).append(NEVER - 1)
            continue
        for x in o.src:
            fetch(x, i, o.src)
        r = tuple(reg[x] for x in o.src)
        dead = [x for x in dict.fromkeys(o.src) if next_use(x, i + 1) == NEVER]
        if o.kind == "st":
            out.append(("st", r[0], (), o.n))
            for x in dead:
                free.append(reg.pop(x))
            continue
        if o.kind in TIED:
            if o.src[0] in dead:
                reg[o.d] = reg.pop(o.src[0])
                dead.remove(o.src[0])
            else:
                reg[o.d] = get(i, o.src)
                out.append(("mov", reg[o.d], (r[0],), 0))
        for x in dead:
            free.append(reg.pop(x))
        if o.kind not in TIED:
            reg[o.d] = get(i + 1, o.src)
        out.append((o.kind, reg[o.d], r, o.n))
    for x in results:
        fetch(x, NEVER - 1, results)
    return out, [reg[x] for x in results]


def pair(out):
    """Merges loads and stores of neighbouring addresses into LDP and STP."""
    out = list(out)
    for i, a in enumerate(out):
        if not a or a[0] not in ("ld", "st"):
            continue
        for j in range(i + 1, min(len(out), i + PAIR_WINDOW)):
            b = out[j]
            if not b or b[0] != a[0] or b[3][0] != a[3][0] or abs(b[3][1] - a[3][1]) != 16 or b[1] == a[1]:
                continue
            lo, hi = (a, b) if a[3][1] < b[3][1] else (b, a)
            if lo[3][1] % 32:       # keep to one way of pairing
                continue
            m = (a[0] + "p", lo[1], (hi[1],), lo[3])
            between = [x for x in out[i + 1:j] if x]

            def touches(x, y):      # memory of x and y may overlap
                return x[3][0] == y[3][0] and -32 < x[3][1] - y[3][1] < 32

            if a[0] == "ld":        # b moves up to a
                if all(x[1] != b[1] and b[1] not in x[2]
                       and not (x[0] in ("st", "stp") and touches(x, b)) for x in between):
                    out[i], out[j] = m, None
                    break
            else:                   # a moves down to b
                if all((x[1] != a[1] or x[0] in ("st", "stp")) and not (x[0] == "ldp" and x[2][0] == a[1])
                       and not (x[0] in ("ld", "ldp") and touches(x, a)) for x in between):
                    out[i], out[j] = None, m
                    break
    return [x for x in out if x]


def text(o):
    kind, d, r, n = o
    if kind in ("ld", "st", "ldp", "stp"):
        at = f"{n[1]}({n[0]})"
        return {
            "ld": lambda: f"FMOVQ {at}, F{d}",
            "st": lambda: f"FMOVQ F{d}, {at}",
            "ldp": lambda: f"FLDPQ {at}, (F{d}, F{r[0]})",
            "stp": lambda: f"FSTPQ (F{d}, F{r[0]}), {at}",
        }[kind]()
    if kind == "zero":
        return f"VEOR V{d}.B16, V{d}.B16, V{d}.B16"
    if kind == "dup":       # n is a general register
        return f"VDUP {n}, V{d}.S4"
    if kind in SM3:         # not known to the Go assembler
        m = 0xce400000 | r[1] << 16 | d
        if kind == "sm3ss1":
            a, t = f"v{d}.4s, v{r[0]}.4s, v{r[1]}.4s, v{r[2]}.4s", m | r[2] << 10 | r[0] << 5
        elif kind[3:7] == "part":
            m = 0xce60c000 | (kind[-1] == "2") << 10 | r[2] << 16 | r[1] << 5 | d
            a, t = f"v{d}.4s, v{r[1]}.4s, v{r[2]}.4s", m
        else:
            m = 0xce408000 | (kind[-1] == "b") << 10 | (kind[5] == "2") << 11 | r[2] << 16 | n << 12 | r[1] << 5 | d
            a, t = f"v{d}.4s, v{r[1]}.4s, v{r[2]}.s[{n}]", m
        return f"WORD ${t:#010x} // {kind} {a}"
    x, y = r[0], r[-1]
    return {
        "add": f"VADD V{y}.S4, V{x}.S4, V{d}.S4",
        "eor": f"VEOR V{y}.B16, V{x}.B16, V{d}.B16",
        "rev32h": f"VREV32 V{x}.H8, V{d}.H8",       # rotation by 16
        "tbl": f"VTBL V{y}.B16, [V{x}.B16], V{d}.B16",
        "shl": f"VSHL ${n}, V{x}.S4, V{d}.S4",
        "rev32b": f"VREV32 V{x}.B16, V{d}.B16",     # byte swap
        "ext": f"VEXT ${n}, V{y}.B16, V{x}.B16, V{d}.B16",
        "eor3": f"VEOR3 V{y}.B16, V{r[1] if len(r) > 1 else 0}.B16, V{x}.B16, V{d}.B16",
        "zip1s": f"VZIP1 V{y}.S4, V{x}.S4, V{d}.S4",
        "zip2s": f"VZIP2 V{y}.S4, V{x}.S4, V{d}.S4",
        "zip1d": f"VZIP1 V{y}.D2, V{x}.D2, V{d}.D2",
        "zip2d": f"VZIP2 V{y}.D2, V{x}.D2, V{d}.D2",
        "mov": f"VMOV V{x}.B16, V{d}.B16",
        "bsl": f"VBSL V{y}.B16, V{r[1] if len(r) > 1 else 0}.B16, V{d}.B16",
        "bif": f"VBIF V{y}.B16, V{r[1] if len(r) > 1 else 0}.B16, V{d}.B16",
        "usra": f"VUSRA ${n}, V{y}.S4, V{d}.S4",
        "sri": f"VSRI ${n}, V{y}.S4, V{d}.S4",
    }[kind]


def emit(ops, results=(), stats="", regs=range(32), pool=(), **model):
    """Prints the assembly and returns the registers of the results."""
    import sys
    order, cycles = schedule(ops, **model)
    out, res = alloc(order, results, regs, pool)
    out = pair(out)
    if stats:
        n = {}
        for o in out:
            n[o[0]] = n.get(o[0], 0) + 1
        print(stats, cycles, "cycles,", len(out), "instructions", n, file=sys.stderr)
    print("\n".join("\t" + text(o) for o in out))
    return res
