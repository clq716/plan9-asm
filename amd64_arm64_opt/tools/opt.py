#!/usr/bin/env python3
"""Compare the official arm64 assembly in upstream/amd64_arm64/ with faster versions for Kunpeng 920B.

  opt.py show  <dir> ...             official arm64 assembly, its declarations, benchmark sizes used so far
  opt.py new   <dir> ...             start a replacement: upstream/ (official code), declarations, test and benchmark skeleton
  opt.py try   <dir> [--label RE]    build here, one quick test run and the benchmarks on a free 920B core (3 s): the working loop
  opt.py check <dir> ...             finish a replacement: more seeds, 128-bit vectors, every block executed, register lint, benchmarks
  opt.py keep  <dir> ... --why TEXT  the official version stays: copies it and records the reason
  opt.py clone <done> <new> [a=b]    copy a finished replacement to a directory with the same function from another project
  opt.py gen   <dir> ...             regenerate the .s files listed under "gen" in opt.json
  opt.py dis   <dir> [--official]    disassembly of the replacement or of the official code
  opt.py full  [<dir> ...]           acceptance: more seeds, both machines, mutation testing, then benchmarks on quiet machines
  opt.py status                      what is finished, open or changed

<dir> is a directory below upstream/amd64_arm64/ or amd64_arm64_opt/ (without isolated/ and standalone/).
Tests are cross-compiled here and run on the machines in the JSON file named by OPT_HOSTS:
  {"key": "~/.ssh/id", "hosts": {"a": {"ssh": "user@host", "work": "/root/x", "cores": [1,2,3]}, "b": {...}}}
Working files go to OPT_STATE (default: tools/.state).
"""
import argparse
import concurrent.futures as cf
import contextlib
import csv
import fcntl
import hashlib
import io
import json
import os
import random
import re
import shutil
import subprocess
import sys
import tarfile
import time
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
ROOT = TOOLS.parent
REPO = ROOT.parent
UPSTREAM = REPO / "upstream"
STATE = Path(os.environ.get("OPT_STATE") or TOOLS / ".state")
MODULE = "plan9asm/amd64_arm64_opt"
GOENV = dict(os.environ, GOOS="linux", GOARCH="arm64", CGO_ENABLED="0", GOWORK="off", GOFLAGS="-mod=mod", GOTOOLCHAIN="local", GOPROXY="off")

def sh(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, **kw)


def die(msg):
    sys.exit("opt.py: " + msg)


def declarations(files):
    if not files:
        return []
    exe = STATE / "decls"
    if not exe.exists() or exe.stat().st_mtime < (TOOLS / "decls/main.go").stat().st_mtime:
        STATE.mkdir(parents=True, exist_ok=True)
        tmp = STATE / f"decls.{os.getpid()}"
        p = sh(["go", "build", "-o", str(tmp), "./tools/decls"], cwd=ROOT)
        if p.returncode:
            die(p.stderr)
        tmp.replace(exe)
    return json.loads(sh([str(exe), *map(str, files)]).stdout)


def slug(port):
    return port.replace("/", "__")


def digest(paths):
    h = hashlib.sha256()
    for p in sorted(paths):
        h.update(p.name.encode() + b"\0" + p.read_bytes() + b"\0")
    return h.hexdigest()[:16]


# ---------------------------------------------------------------- corpus

_index = None
CLASH = {  # the go command refuses import paths in one build that differ only in case
    "getG": "getG/linux_mockey", "compareAndSwapUint64": "compareAndSwapUint64/linux_gvisor", "loadUint32": "loadUint32/linux_gvisor", "swapUint32": "swapUint32/linux_gvisor", "swapUint64": "swapUint64/linux_gvisor"}


def opt_dir(test_path):
    out = "/".join(p.lstrip("_") for p in test_path.split("/")[1:] if p not in ("isolated", "standalone"))
    return CLASH.get(out, out)


def index():
    """directory below amd64_arm64_opt -> (directory of the official code, its implementations)"""
    global _index
    if _index is None:
        _index = {}
        for v in json.load(open(UPSTREAM / "index.json"))["variants"]:
            if v["category"] == "amd64_arm64":
                _index.setdefault(opt_dir(v["test_path"]), (v["test_path"], []))[1].append(v)
    return _index


def norm(arg):
    a = os.path.normpath(arg)
    if a.startswith("../"):
        a = str(Path(a).resolve())
    for base in (str(REPO) + "/", "upstream/", "amd64_arm64_opt/"):
        a = a.removeprefix(base)
    if a.startswith("amd64_arm64/"):
        a = opt_dir(a)
    a = CLASH.get(a, a)
    if a not in index():
        c = [d for d in index() if d.startswith(a + "/")]
        if len(c) != 1:
            die(f"{arg}: " + ("choose one of " + " ".join(c) if c else "not in the index"))
        a = c[0]
    return a


def functions(d):
    """arm64 function names of a directory, without duplicates"""
    return list(dict.fromkeys(v["arm_symbol"] for v in index()[d][1]))


_tests = {}


def official(d):
    """The files of the official package that are compiled for linux/arm64: {relative name: path}"""
    t = UPSTREAM / index()[d][0]
    p = sh(["go", "list", "-json=GoFiles,SFiles,HFiles,TestGoFiles", *(["-tags", "race"] if any(v["tag"] == "race" for v in index()[d][1]) else []), "."], cwd=t, env=GOENV)
    if p.returncode:
        die(f"{t}: {p.stderr}")
    j = json.loads(p.stdout)
    out = {f: t / f for k in ("GoFiles", "SFiles", "HFiles") for f in j.get(k) or []}
    _tests[d] = [t / f for f in j.get("TestGoFiles") or []]
    todo = list(out.values())
    for f in todo:
        if f.suffix in (".s", ".h"):
            for q in included(f, t):
                if q.suffix != ".s" and q.is_relative_to(t) and str(q.relative_to(t)) not in out:
                    out[str(q.relative_to(t))] = q
                if q not in todo:
                    todo.append(q)
    return out


def included(f, t):
    for inc in re.findall(r'^\s*#include\s+"([^"]+)"', f.read_text(errors="replace"), re.M):
        for q in (f.parent / inc, t / inc):
            q = Path(os.path.normpath(q))
            if q.exists():
                yield q
                break


def text_of(f, t):
    """A file of the official package; assembly that it includes from other directories is put in place of the #include line"""
    s = f.read_text(errors="surrogateescape")
    if f.suffix in (".s", ".h"):
        for inc in re.findall(r'^\s*#include\s+"([^"]+)"', s, re.M):
            q = next((q for q in (Path(os.path.normpath(f.parent / inc)), Path(os.path.normpath(t / inc))) if q.exists()), None)
            if q and (q.suffix == ".s" or not q.is_relative_to(t)):
                s = re.sub(r'^\s*#include\s+"' + re.escape(inc) + r'".*\n?', lambda m: text_of(q, t).rstrip("\n") + "\n", s, count=1, flags=re.M)
    if f.suffix in (".s", ".go"):  # versions for programs built with -race: the tests run without it
        s = re.sub(r"^(//go:build .*?)race && ", r"\1", s, flags=re.M)
        s = re.sub(r"^//go:build race\n|^// \+build race.*\n", "", s, flags=re.M)
    return s


def cmd_show(a):
    base = STATE / "official.json"
    ns = json.load(open(base)) if base.exists() else {}
    for arg in a.dirs:
        d = norm(arg)
        t, vs = index()[d]
        print(f"=== upstream/{t} -> amd64_arm64_opt/{d}" + (" (exists)" if (ROOT / d / "opt.json").exists() else ""))
        for v in vs:
            print(f"* {v['variant']} {v['arm_symbol']} {v['signature']} instructions={v['arm64_instructions']} from {v['files']['arm64']['upstream_files'][0]} projects={','.join(v['projects'])[:120]}")
        if ns.get(t):
            print("  official, corpus benchmark: " + ", ".join(f"{n} {x:g} ns" for n, x in ns[t][:6]))
        fs = official(d)
        same = [x for x in index() if x != d and any(w["files"]["arm64"]["sha256"] == v["files"]["arm64"]["sha256"] for w in index()[x][1] for v in vs)]
        if same:
            print("  same official code: " + " ".join(same))
        for n, p in fs.items():
            if a.brief:
                print("  " + n)
            elif n != "features.go":
                text = text_of(p, UPSTREAM / t).splitlines()
                print(f"----- {n} ({len(text)} lines)")
                print("\n".join(text[:a.lines]) + (f"\n... {len(text) - a.lines} more lines" if len(text) > a.lines else ""))


# ---------------------------------------------------------------- scaffolding

def closure(pool, names):
    out, todo = [], set(names)
    while todo:
        hit = [x for x in pool if x not in out and x["Kind"] in ("const", "type", "var", "func") and todo & set(x["Names"])]
        out += hit
        todo = {u for x in hit for u in x["Uses"]} if hit else set()
    return [x["Text"] for x in pool if x in out]


def missing_types(d, fs, dest, pkg):
    """types_arm64.go: what the official package leaves to its test files"""
    go = [p for n, p in fs.items() if n.endswith(".go")]
    main, tests = declarations(go), declarations(_tests[d])
    names = {n for x in main for n in x["Names"]}
    asm = "".join(text_of(p, UPSTREAM / index()[d][0]) for n, p in fs.items() if not n.endswith(".go"))
    body = closure(tests, (set(re.findall(r"·(\w+)", asm)) | {u for x in main if x["Kind"] == "asm" for u in x["Uses"]}) - names)
    if body:
        text = "\n\n".join(body)
        imports = [i for i in ("unsafe", "math/bits", "encoding/binary", "syscall") if re.search(rf"\b{i.split('/')[-1]}\.", text)]
        (dest / "types_arm64.go").write_text(f"package {pkg}\n\n" + "".join(f'import "{i}"\n' for i in imports) + "\n// Declared in the test files of the official package.\n\n" + text + "\n")
        sh(["gofmt", "-w", str(dest / "types_arm64.go")])


def write_decl(d, fs, dest):
    """decl_arm64.go: the declarations and what they and the assembly need from the official Go files"""
    go = [p for n, p in fs.items() if n.endswith(".go")]
    decls = declarations(go)
    have = {n for x in decls for n in x["Names"]}
    decls += [x for x in declarations(_tests[d]) if x["Kind"] in ("const", "type", "var") and not have & set(x["Names"])]
    asm = "".join(text_of(p, UPSTREAM / index()[d][0]) for n, p in fs.items() if not n.endswith(".go"))
    fns = functions(d)
    sigs = [x for x in decls if x["Kind"] == "asm" and x["Names"][0] in fns]
    others = [x for x in decls if x["Kind"] == "asm" and x["Names"][0] not in fns and re.search(rf"^TEXT\s+(runtime)?·{x['Names'][0]}\b", asm, re.M)]
    used = set(re.findall(r"·(\w+)", asm)) | set(re.findall(r"\b\w+?_(\w+)\b", asm)) | {u for x in sigs + others for u in x["Uses"]}
    body = closure(decls, used - {x["Names"][0] for x in sigs + others})
    pkg = re.search(r"^package (\w+)", go[0].read_text(), re.M)[1]
    text = re.sub(r"\bstd\.", "syscall.", "\n\n".join(body))  # test files import syscall as std
    noesc = {m for p in go for m in re.findall(r"//go:noescape\s*\n(?://.*\n)*func (\w+)", p.read_text())}
    for x in sigs + others:
        n = x["Names"][0]
        text += ("\n\n//go:noescape" if n in noesc else "\n") + "\n" + x["Text"]
    imports = [i for i in ("unsafe", "math/bits", "encoding/binary", "syscall") if re.search(rf"\b{i.split('/')[-1]}\.", text)]
    link = [m for p in go for m in re.findall(r"^//go:linkname .*$", p.read_text(), re.M) if m.split()[1] in text]
    if link and "unsafe" not in imports:
        imports.append('_ "unsafe"')
    imp = "".join("import " + (i if i.startswith("_") else f'"{i}"') + "\n" for i in imports)
    (dest / "decl_arm64.go").write_text(f"package {pkg}\n\n{imp}\n" + "".join(l + "\n" for l in link) + "\n" + text + "\n")
    sh(["gofmt", "-w", str(dest / "decl_arm64.go")])
    return pkg, sigs


def copy_official(d, fs, dest, go=True):
    for n, p in fs.items():
        if go or not n.endswith(".go"):
            (dest / n).parent.mkdir(parents=True, exist_ok=True)
            (dest / n).write_text(text_of(p, UPSTREAM / index()[d][0]), errors="surrogateescape")


def licence(d):
    t = UPSTREAM / index()[d][0]
    for p in (t / "LICENSE", t.parent / "LICENSE"):
        if p.exists() and p.parent != UPSTREAM / "amd64_arm64":
            shutil.copyfile(p, ROOT / d / "LICENSE")
            return


def cmd_new(a):
    for arg in a.dirs:
        d = norm(arg)
        t, vs = index()[d]
        dest = ROOT / d
        if (dest / "opt.json").exists():
            print(f"{d} already exists")
            continue
        fs, fns = official(d), functions(d)
        copy_official(d, fs, dest / "upstream")
        pkg, sigs = write_decl(d, fs, dest)
        up = lambda n: "Official" + n[0].upper() + n[1:]
        (dest / "upstream/export_arm64.go").write_text(f"package {pkg}\n\n// Exported for the comparison with the replacement.\nvar (\n" + "".join(f"\t{up(n)} = {n}\n" for n in fns) + ")\n")
        sh(["gofmt", "-w", str(dest / "upstream/export_arm64.go")])
        missing_types(d, fs, dest / "upstream", pkg)
        if pkg == "main":  # a program cannot be imported
            for p in (dest / "upstream").rglob("*.go"):
                p.write_text(re.sub(r"^package main$", "package upstream", p.read_text(), flags=re.M))
        licence(d)
        meta = {"variants": [v["variant"] for v in vs], "functions": fns, "verdict": "replace", "cpu": [], "source": "", "how": "", "notes": "", "gen": []}
        (dest / "opt.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1) + "\n")
        fn = fns[0]
        sig = next((x["Text"] for x in sigs if x["Names"][0] == fn), "func " + fn + "()")
        typ = re.sub(r"^func \w+", "func", sig)
        (dest / "opt_arm64_test.go").write_text(f"""package {pkg}

import (
	"fmt"
	"testing"
	{'"unsafe"' if "unsafe." in typ else ""}

	"{MODULE}/{d}/upstream"
	"{MODULE}/internal/check"
)

type optFn = {typ}

var impls = []check.Impl[optFn]{{
	{{Name: "official", Fn: check.Cast[optFn](upstream.{up(fn)})}},
	{{Name: "opt", Fn: {fn}}},
}}

func TestOpt(t *testing.T) {{
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {{
		rng := check.NewRand(1) // the same inputs for every implementation
		_ = rng
		for _, n := range check.Lens(70, 127, 128, 129, 1000) {{
			for k := 0; k < 4; k++ {{
				c := rec.Case(im.Name, fmt.Sprint("n", n))
				c.Out()
			}}
		}}
	}})
}}

func BenchmarkOpt(b *testing.B) {{
	for _, n := range []int{{8, 64, 1024, 16384}} {{
		label, bytes := fmt.Sprint("n=", n), n
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {{
			for i := 0; i < N; i++ {{
			}}
		}})
	}}
}}
""".replace('import "' + pkg, 'import "'))
        if True:
            q = dest / "opt_arm64_test.go"
            q.write_text(q.read_text().replace(f'"{MODULE}/{d}/upstream"', f'upstream "{MODULE}/{d}/upstream"'))
        r = sh(["gofmt", "-w", str(dest / "opt_arm64_test.go")])
        b = sh(["go", "build", f"./{d}/upstream"], cwd=ROOT, env=GOENV)
        print(f"created amd64_arm64_opt/{d}: functions {', '.join(fns)}; write {fn}_arm64.s, then the test and the benchmark" + (("\n  upstream/ does not build: " + b.stderr[:1500]) if b.returncode else "") + r.stderr[:500])


def cmd_keep(a):
    for arg in a.dirs:
        d = norm(arg)
        t, vs = index()[d]
        dest = ROOT / d
        for p in list(dest.glob("*")) if (dest / "opt.json").exists() else []:
            shutil.rmtree(p) if p.is_dir() and p.name in ("upstream", "csrc", "testdata") else p.unlink() if p.is_file() else None
        dest.mkdir(parents=True, exist_ok=True)
        fs = official(d)
        copy_official(d, fs, dest, go=False)
        build = lambda: sh(["go", "vet", "-asmdecl=false", "-framepointer=false", f"./{d}"], cwd=ROOT, env=GOENV)
        write_decl(d, fs, dest)
        r = build()
        if r.returncode:  # fall back to the complete official package
            first = r.stderr
            (dest / "decl_arm64.go").unlink()
            copy_official(d, fs, dest)
            r = build()
            if r.returncode:
                print(f"{d}: does not build\n{first[:800]}\n{r.stderr[:1200]}")
                continue
        licence(d)
        meta = {"variants": [v["variant"] for v in vs], "functions": functions(d), "verdict": "keep", "class": a.kind, "why": a.why, "source": t}
        (dest / "opt.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1) + "\n")
        print(f"kept {d}")


def cmd_clone(a):
    src, dst = norm(a.src), norm(a.dst)
    s, q = ROOT / src, ROOT / dst
    if json.loads((s / "opt.json").read_text())["verdict"] != "replace":
        die(f"{src} is not a replacement")
    if (q / "opt.json").exists():
        if any(q.glob("*.s")) and not a.force:
            die(f"{dst} already has assembly, use --force to replace it")
        shutil.rmtree(q)
    cmd_new(argparse.Namespace(dirs=[dst]))
    fs = official(dst)
    pkgs = [re.search(r"^package (\w+)", next(p for n, p in official(x).items() if n.endswith(".go")).read_text(), re.M)[1] for x in (src, dst)]
    ren = [("package " + pkgs[0], "package " + pkgs[1]), (f'"{MODULE}/{src}/', f'"{MODULE}/{dst}/')] + [tuple(x.split("=", 1)) for x in a.rename]
    skip = {"upstream"} | ({"decl_arm64.go"} if a.keep_decl else set())
    for p in s.rglob("*"):
        rel = p.relative_to(s)
        if not p.is_file() or rel.parts[0] in skip or p.name in ("LICENSE", "opt.json"):
            continue
        name = str(rel)
        for x, y in ren[2:]:
            name = re.sub(rf"\b{re.escape(x)}(?=\b|_)", y, name)
        (q / name).parent.mkdir(parents=True, exist_ok=True)
        text = p.read_text()
        for x, y in ren:
            text = re.sub(r"(?<![A-Za-z0-9_])" + re.escape(x) + r"(?![A-Za-z0-9_])", y, text) if re.match(r"^\w", x) else text.replace(x, y)
        (q / name).write_text(text)
    old, new = json.loads((s / "opt.json").read_text()), json.loads((q / "opt.json").read_text())
    text = json.dumps({k: v for k, v in old.items() if k not in ("variants", "functions")}, ensure_ascii=False)
    for x, y in ren[2:]:
        text = re.sub(r"(?<![A-Za-z0-9_])" + re.escape(x) + r"(?![A-Za-z0-9_])", y, text)
    (q / "opt.json").write_text(json.dumps({"variants": new["variants"], "functions": new["functions"], **json.loads(text)}, ensure_ascii=False, indent=1) + "\n")
    print(f"cloned {src} -> {dst}; now run check")


def generate(port, extra):
    tool = os.environ.get("C2PLAN9") or die("C2PLAN9 must name c2plan9.py")
    if True:
        d = ROOT / port
        meta = json.loads((d / "opt.json").read_text())
        if not meta.get("gen"):
            die(f'{port}: opt.json has no "gen" entries, e.g. {{"c":"csrc/x.c","func":"x_neon","sig":"func X(dst, a []byte) int","march":"armv8.2-a+sve","out":"X_arm64.s"}}')
        outs = {}
        for g in meta["gen"]:
            if g.get("cmd"):
                p = sh(g["cmd"], cwd=d)
                if p.returncode:
                    print((p.stdout + p.stderr)[-3500:])
                    die(f"{port}: {' '.join(g['cmd'])} failed")
                if p.stdout:
                    (d / g["out"]).write_text(p.stdout)
                sh(["gofmt", "-w", str(d / g["out"])]) if g["out"].endswith(".go") else None
                print(f"{port}/{g['out']}: written by {' '.join(g['cmd'])}")
                continue
            outs.setdefault(g.get("out") or re.search(r"func (\w+)", g["sig"])[1] + "_arm64.s", []).append(g)
        for out, gs in outs.items():
            vs = []
            for g in gs:
                v = {"input": str(d / g["c"]), "c_func": g["func"], "go_sig": g["sig"], "march": g.get("march", "armv8.2-a+sve"), "opt_level": g.get("opt", "O3")}
                if g.get("cflags"):
                    v["cflags"] = g["cflags"]
                if g.get("slice_mode"):
                    v["slice_mode"] = g["slice_mode"]
                vs.append(v)
            work = STATE / "gen" / slug(port)
            work.mkdir(parents=True, exist_ok=True)
            m = work / (out + ".json")
            m.write_text(json.dumps({"output_s": str(d / out), "output_go": str(work / "decl.go"), "package": "p", "build_tags": "arm64", "variants": vs}))
            cmd = [sys.executable, tool, "--batch", str(m), "--go", shutil.which("go")] + extra
            p = sh(cmd, env=dict(os.environ, C2PLAN9_NO_DEFAULT_INCLUDES="1"))
            text = (p.stdout + p.stderr).strip()
            if p.returncode:
                print(text[-3500:])
                die(f"{port}/{out}: generation failed")
            text_s = re.sub(r"\A(//.*\n)+", lambda m: "// Code generated by c2plan9.py from " + ", ".join(dict.fromkeys(g["c"] for g in gs))
                            + "; DO NOT EDIT.\n" + "".join(l + "\n" for l in m[0].splitlines() if "build" in l), (d / out).read_text(), count=1)
            (d / out).write_text(text_s)
            keep = [l.strip() for l in text.splitlines() if re.search(r"warn|警告|spill|SPILL|BLOAT|stack|栈", l, re.I) and not re.match(r'\s*"(code|\w+)": ("?[A-Z_]+"?|0|\[\]?),?$', l)]
            n = sum(1 for l in (d / out).read_text().splitlines() if re.match(r"\s+[A-Z]", l) and "PCALIGN" not in l)
            print(f"{port}/{out}: {n} instructions" + ("\n" + "\n".join(keep[:12]) if keep else ""))


def refresh(port):
    """Run the generators if their input is newer than their output."""
    d = ROOT / port
    gens = json.loads((d / "opt.json").read_text()).get("gen", [])
    outs = [d / (g.get("out") or re.search(r"func (\w+)", g["sig"])[1] + "_arm64.s") for g in gens]
    cs = [p for p in (d / "csrc").glob("*") if p.suffix in (".c", ".h", ".py", ".go")]
    # opt.json also holds the notes, so only the gen entries themselves count
    stamp = STATE / "gen" / (slug(port) + ".gen")
    now = json.dumps(gens, sort_keys=True)
    old = stamp.read_text() if stamp.exists() else None
    if not outs or all(o.exists() for o in outs) and (old in (now, None)) and min(o.stat().st_mtime for o in outs) >= max([p.stat().st_mtime for p in cs], default=0):
        if outs and old is None:
            stamp.parent.mkdir(parents=True, exist_ok=True)
            stamp.write_text(now)
        return False
    generate(port, [])
    for o in outs:
        os.utime(o)
    stamp.parent.mkdir(parents=True, exist_ok=True)
    stamp.write_text(now)
    return True


# Optional CPU features, named as in /proc/cpuinfo, and the instructions that need them.
FEATURES = {
    "sve": r"\b[zp]\d+\b|^(rdvl|addvl|cnt[bhwd]|inc[bhwd]|dec[bhwd]) ", "aes": r"^aes", "pmull": r"^pmull2? v\d+\.1q", "sha1": r"^sha1", "sha2": r"^sha256",
    "sha512": r"^sha512", "sha3": r"^(eor3|rax1|xar|bcax) ", "sm3": r"^sm3", "sm4": r"^sm4", "crc32": r"^crc32", "atomics": r"^(ldadd|ldset|ldclr|ldeor|swp|cas)",
    "asimdrdm": r"^sqrdml[as]h ", "asimddp": r"^[us]dot v", "i8mm": r"^(usdot|sudot|usmmla|ummla|smmla) v", "asimdhp": r"^f(?!cvtn)\w+ v\d+\.[48]h",
    "fcma": r"^(fcmla|fcadd) v", "asimdfhm": r"^fml[as]l2? v", "ecv": r"cntvctss|s3_3_c14_c0_6", "jscvt": r"^fjcvtzs ", "flagm": r"^(cfinv|rmif|setf8|setf16)\b", "svei8mm": r"^(usdot|sudot|usmmla|ummla|smmla) z"}


def lint(dis, source):
    bad = []
    for name, lines in dis.items():
        for a, d in lines.items():
            op = d.split(" ")[0]
            if op in ("nop", "udf") or d.startswith("."):
                continue
            where = f"{name}+{int(a):#x}: {d}"
            if re.search(r"\b[wx]18\b", d):
                bad.append("uses R18 (platform register): " + where)
            if re.search(r"\b[wx]28\b", d) and not re.match(r"ldr x16, \[x28(, #0x10)?\]|ldr x16, \[x28, #16\]", d):
                bad.append("touches R28 (g): " + where)
            if op in ("bl", "blr", "br", "svc", "brk") and "morestack" not in d:
                bad.append("call or trap, explain it in notes: " + where)
            if re.search(r"\bx29\b", d) and not re.match(r"(stur x29, \[sp, #-(0x)?8\]|sub x29, sp, #(0x)?8|ldp x29, x30, \[sp, #-(0x)?8\]|ldur x29, \[sp, #-(0x)?8\]|stp x29, x30, \[|add x29, sp, (#|x27$))", d):
                bad.append("touches R29 (frame pointer): " + where)
            if re.search(r"\b[wx]27\b", d) and re.search(r"\bR27\b|\b[wx]27\b", source):
                bad.append("uses R27 (assembler temporary), check it is not clobbered: " + where)
    seen = {}
    for b in bad:
        seen.setdefault(b.split(":")[0], []).append(b)
    return [x for v in seen.values() for x in v[:3]] + [f"... {len(v) - 3} more: {k}" for k, v in seen.items() if len(v) > 3]


# ---------------------------------------------------------------- running

def hosts():
    f = os.environ.get("OPT_HOSTS") or die("OPT_HOSTS is not set")
    return json.load(open(f))


@contextlib.contextmanager
def core(want="", n=1):
    """Reserve free cores on one machine: (host name, core numbers)"""
    h = hosts()["hosts"]
    (STATE / "slots").mkdir(parents=True, exist_ok=True)
    t0, told, mine = time.time(), False, None
    while True:
        names = [x for x in h if not want or x == want]
        random.shuffle(names)
        if n > 2:  # several cores are rarely free at once: keep new jobs away from one machine for a moment
            mine = mine or STATE / "slots" / f"{names[0]}.wait"
            names = [mine.stem]
            mine.touch()
        else:
            held = {p.stem for p in (STATE / "slots").glob("*.wait") if time.time() - p.stat().st_mtime < 5}
            names = [x for x in names if x not in held]
        for name in names:
            got = []
            for c in random.sample(h[name]["cores"], len(h[name]["cores"])):
                f = open(STATE / "slots" / f"{name}.{c}", "w")
                try:
                    fcntl.flock(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    got.append((c, f))
                except OSError:
                    f.close()
                if len(got) == n:
                    try:
                        if mine:
                            mine.unlink(missing_ok=True)
                        yield name, sorted(c for c, _ in got)
                    finally:
                        for _, f in got:
                            f.close()
                    return
            for _, f in got:
                f.close()
        if time.time() - t0 > 30 and not told:
            told = print("... waiting for a free core", file=sys.stderr, flush=True) or True
        time.sleep(0.2)


def build(d, race=False):
    out = STATE / "bin" / f"{slug(d)}.{os.getpid()}.{time.time_ns()}"
    out.parent.mkdir(parents=True, exist_ok=True)
    p = sh(["go", "test", "-c", "-trimpath", "-ldflags=-w", "-o", str(out), f"./{d}"], cwd=ROOT, env=GOENV)
    if p.returncode or not out.exists():
        print((p.stdout + p.stderr).replace(d + "/", "")[-3500:])
        die(f"{d}: does not compile" if p.returncode else f"{d}: no test files")
    data = out.read_bytes()
    out.unlink()
    return data


def symbols(d, up=False):
    """Assembly functions as they are named in the binary: {symbol: short name}"""
    out = {}
    base = ROOT / d / "upstream" if up else ROOT / d
    for p in base.rglob("*.s") if up else base.glob("*.s"):
        for m in re.finditer(r"^[ \t]*TEXT\s+([^\s(<]*)(<>)?[^(]*\(SB\)", p.read_text(errors="replace"), re.M):
            n = m[1].split("·")[-1]
            if "·" in m[1] and not m[1].startswith("·"):
                out[m[1].split("·")[0].replace("∕", "/") + "." + n] = n
            else:
                out[n if m[2] or "·" not in m[1] else f"{MODULE}/{d}{'/upstream' if up else ''}.{n}"] = n
    return out


def remote(d, job, want="", ncores=1, binary=None, timeout=1800):
    """Run a job (remote.py) with the tests of a directory on free cores; returns its JSON result."""
    h = hosts()
    binary = binary or build(d)
    with core(want, ncores) as (host, cores):
        job = dict(job, cores=cores)
        job.setdefault("symbols", symbols(d))
        buf = io.BytesIO()
        with tarfile.open(fileobj=buf, mode="w:gz", compresslevel=1) as tar:
            files = {"t.test": binary, "job.json": json.dumps(job).encode(), "remote.py": (TOOLS / "remote.py").read_bytes()}
            for f in (ROOT / d / "testdata").rglob("*"):
                if f.is_file():
                    files[str(f.relative_to(ROOT / d))] = f.read_bytes()
            for dst, data in files.items():
                i = tarfile.TarInfo(dst)
                i.size = len(data)
                tar.addfile(i, io.BytesIO(data))
        w = h["hosts"][host]
        name = f"{w['work']}/jobs/{os.getpid()}-{time.time_ns()}"
        ctl = os.environ.get("XDG_RUNTIME_DIR", "")
        mux = ["-o", "ControlMaster=auto", "-o", f"ControlPath={ctl}/opt-%C-{cores[0] % 4}", "-o", "ControlPersist=300"] if ctl else []
        cmd = ["ssh", "-i", os.path.expanduser(h["key"]), "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", "ConnectTimeout=15", *mux, w["ssh"],
               f"mkdir -p {name} && cd {name} && tar xzmf - && ulimit -c 0 && exec python3 remote.py"]
        for attempt in range(4):
            p = subprocess.run(cmd, input=buf.getvalue(), capture_output=True, timeout=timeout)
            if p.returncode != 255:  # 255: the connection itself failed
                break
            time.sleep(1 + 2 * attempt)
    try:
        return dict(json.loads(p.stdout), host=host)
    except ValueError:
        die(f"job failed ({p.returncode}): {p.stderr.decode()[-1500:]} {p.stdout.decode()[-500:]}")


def sources(d):
    return [p for p in (ROOT / d).rglob("*") if p.is_file() and p.suffix in (".s", ".go", ".h", ".c", ".py")]


def table(b):
    """official against opt, and everything else that was measured"""
    ns, who, labels = b["ns"], [], []
    for n in ns:
        w, l = n.split("/", 1) if "/" in n else (n, "")
        who += [w] if w not in who else []
        labels += [l] if l not in labels else []
    if not labels:
        return ["no benchmark results " + b["text"]]
    c = b.get("clock")
    out = [f"clock {c[0]:.2f}-{c[1]:.2f} GHz during the benchmarks, times are scaled to 2.9 GHz"] if c and c[0] < 2.84 else []
    out += ["ns/op on 920B" + " " * 11 + "".join(f"{w.replace('asm:', '')[:15]:>16}" for w in who) + "   official/opt   opt cycles"]
    for l in labels:
        o, n = ns.get(f"asm:official/{l}"), ns.get(f"asm:opt/{l}")
        out.append(f"{l[:23]:<24}" + "".join(f"{ns[f'{w}/{l}']:>16.5g}" if f"{w}/{l}" in ns else " " * 16 for w in who) + (f"{o / n:>14.2f}x" if o and n else " " * 15) + (f"{n * 2.9:>13.5g}" if n else ""))
    return out + ([b["text"][-800:]] if b["text"] else [])


def pattern(label):
    return "././" + label if label == "." or "/" in label else "|".join(f"{'./' * k}({label})" for k in (2, 3, 4))


def cmd_try(a):
    bad = 0
    for arg in a.dirs:
        d = norm(arg)
        refresh(d)
        cores = max(a.cores, json.loads((ROOT / d / "opt.json").read_text()).get("cores", 1))
        out = remote(d, {"test": [0], "timeout": 120, "disassemble": True, "bench": None if a.nobench else {"time": a.time, "count": a.count, "match": pattern(a.label)}}, a.host, cores)
        t = out["test"]
        print(f"=== {d}: " + (f"test ok in {t['seconds']} s, " + " | ".join(re.sub(r"^\S+: ", "", n) for n in t["notes"] if "COMPARED" in n or "skipped" in n) if not t["code"] else "TEST FAILS\n" + t["text"]))
        if t["vl16"]:
            print("fails with 128-bit SVE vectors:\n" + t["vl16"][:1200])
        if out.get("bench"):
            print("\n".join(table(out["bench"])))
        bad += bool(t["code"])
    sys.exit(bool(bad))


def features(dis):
    text = [t for l in dis.values() for t in l.values()]
    return [f for f, r in FEATURES.items() if any(re.search(r, t) for t in text)]


def check(d, a, seeds=8, mutate=0, want="", bench=True, count=5):
    dest = ROOT / d
    meta = json.loads((dest / "opt.json").read_text())
    if meta["verdict"] != "replace":
        return None, ["kept, nothing to check"], []
    refresh(d)
    if sh(["gofmt", "-l", str(dest)]).stdout.strip():
        for p in dest.glob("*.go"):
            sh(["gofmt", "-w", str(p)])
    say, problems = [], []
    vet = sh(["go", "vet", f"./{d}"], cwd=ROOT, env=GOENV)
    if vet.returncode:
        problems.append("go vet: " + (vet.stdout + vet.stderr).replace(d + "/", "").strip()[:1500])
    job = {"disassemble": True, "test": list(range(seeds)), "timeout": 240, "mutate": True, "blocks": not mutate, "limit": 0, "workers": 1, "mutation_seconds": mutate or 60}
    if bench:
        job["bench"] = {"time": a.time, "count": count}
    out = remote(d, job, want, meta.get("cores", 1))  # "cores": 2 for tests with several threads
    res = {"dir": d, "sources": digest(sources(d)), "time": time.strftime("%F %T"), "host": out["host"]}
    missing = set(symbols(d).values()) - set(out["functions"])
    if not symbols(d):
        problems.append("no TEXT symbol found, so the instructions were not checked")
    if missing:
        problems.append("TEXT symbols not linked into the test: " + ", ".join(sorted(missing)))
    t = out["test"]
    if t["code"]:
        return res, say + [t["text"]], problems + ["the test fails"]
    if t["vl16"]:
        problems.append("fails with 128-bit SVE vectors, make it independent of the vector length: " + t["vl16"][:1000])
    if not any("COMPARED" in n and "official" in n for n in t["notes"]):
        problems.append("the test does not compare with the official implementation (check.Open, impls)")
    say.append(f"test: {t['seeds']} seeds, {t['seconds']} s, " + " | ".join(re.sub(r"^\S+: ", "", n) for n in t["notes"] if "COMPARED" in n) + (", also with 128-bit vectors" if t["vl16"] == "" else ""))
    res["functions"] = {n: f[1] // 4 for n, f in out["functions"].items()}
    cpu = features(out["disassembly"]) + meta.get("cpu_extra", [])  # cpu_extra: needed, but not visible in the instructions
    if meta.get("cpu") != cpu:
        meta["cpu"] = cpu
        (dest / "opt.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1) + "\n")
    test = "".join(p.read_text() for p in dest.glob("*_test.go"))
    lack = [f for f in cpu if not re.search(rf'Need:\s*"[^"]*\b{f}\b', test)]
    if lack:
        problems.append('the "opt" entry of impls needs Need: "' + " ".join(cpu) + '"')
    ok = meta.get("lint_ok") or {}
    for l in lint(out["disassembly"], "".join(p.read_text() for p in dest.glob("*.s"))):
        say.append("lint: " + l)
        if not any(k in l for k in ok) and not l.startswith("... "):
            problems.append('lint, fix it or excuse it in opt.json: "lint_ok": {"part of the message": "reason"}')
    m = out["mutation"]
    if "error" in m:
        problems.append(m["error"])
    else:
        why = meta.get("survivors") or {}
        alive = [k for k, v in m["results"] if v == "pass"]
        shown = {k: "{0} {1} {2} {3}".format(*k.split("|", 3)) for k in alive}
        never = [s for k, s in shown.items() if "|trap|" in k and not any(w in s for w in why)]
        res["blocks"], res["mutants"] = {"traps": m["traps"], "never": never}, None if not mutate else {"tried": len(m["results"]), "alive": [shown[k] for k in alive if "|trap|" not in k]}
        say.append(f"every {'instruction' if mutate else 'basic block'} replaced by a trap: {m['traps']}, not executed by the tests: {len(never)}" + (f"; mutants {len(m['results']) - m['traps']}, unnoticed {len(res['mutants']['alive'])}" if mutate else ""))
        say += ["  never executed: " + s for s in never[:20]]
        if never:
            problems.append('code that the tests never execute: add inputs, or explain in opt.json "survivors": {"part of the text": "reason"}')
        if len(m["results"]) < m["planned"] and not mutate:
            problems.append("time limit reached before all blocks were tried: make the test faster")
    if bench:
        res["ns"], res["clock"] = out["bench"]["ns"], out["bench"]["clock"]
        say += table(out["bench"])
        r = [(res["ns"][f"asm:official/{l}"] / v, l) for n, v in res["ns"].items() if n.startswith("asm:opt/") for l in [n.split("/", 1)[1]] if f"asm:official/{l}" in res["ns"]]
        if not r:
            problems.append("no benchmark compares official and opt")
        else:
            res["gain"] = [round(min(r)[0], 3), round(max(r)[0], 3)]
            if max(r)[0] < 1.05:
                problems.append("not faster than the official version: improve it or use keep")
            elif min(r)[0] < 0.97 and "慢" not in meta.get("notes", ""):
                problems.append(f"slower than the official version at {min(r)[1]} ({min(r)[0]:.2f}x): fix it, or say so in notes with the word 慢")
    for k in ("source", "how"):
        if not meta.get(k):
            problems.append(f'opt.json "{k}" is empty')
    return res, say, problems


def save(res, problems, sub="results"):
    f = STATE / sub / (slug(res["dir"]) + ".json")
    f.parent.mkdir(parents=True, exist_ok=True)
    f.write_text(json.dumps(dict(res, problems=problems), ensure_ascii=False, indent=1))


def cmd_check(a):
    bad = 0
    with cf.ThreadPoolExecutor(min(4, len(a.dirs))) as ex:
        for d, r in [(norm(x), ex.submit(check, norm(x), a, count=a.count)) for x in a.dirs]:
            res, say, problems = r.result()
            print(f"=== {d}\n" + "\n".join(say))
            problems = list(dict.fromkeys(problems))
            if res:
                save(res, problems)
            print("RESULT: " + ("PASS" if not problems else "NEEDS WORK\n  - " + "\n  - ".join(problems)), flush=True)
            bad += bool(problems)
    sys.exit(bool(bad))


def cmd_full(a):
    """Acceptance of finished directories: results go to OPT_STATE/full/<dir>.json"""
    dirs = [norm(x) for x in a.dirs] or [d for d in index() if (ROOT / d / "opt.json").exists()]
    metas = {d: json.loads((ROOT / d / "opt.json").read_text()) for d in dirs}
    names, t0 = list(hosts()["hosts"]), time.time()
    bad = {}
    for d, m in metas.items():  # kept directories hold exactly the official code
        if m["verdict"] == "keep":
            for n, p in official(d).items():
                q = ROOT / d / n
                if n.endswith((".s", ".h")) and (not q.exists() or q.read_text(errors="replace") != text_of(p, UPSTREAM / index()[d][0])):
                    bad.setdefault(d, []).append(f"{n} differs from the official file")
    vet = sh(["go", "vet", "-asmdecl=false", "-framepointer=false", "./..."], cwd=ROOT, env=GOENV)
    if vet.returncode:
        bad["(module)"] = ["go vet ./...: " + (vet.stdout + vet.stderr)[-3000:]]
    build = sh(["go", "build", "./..."], cwd=ROOT, env=GOENV)  # vet neither assembles nor links
    if build.returncode:
        bad.setdefault("(module)", []).append("go build ./...: " + (build.stdout + build.stderr)[-3000:])
    todo = [d for d, m in metas.items() if m["verdict"] == "replace"]
    print(f"{len(dirs)} directories, {len(dirs) - len(todo)} kept, build checked after {time.time() - t0:.0f} s", flush=True)

    def tests(k, d):
        here, there = names[k % len(names)], names[(k + 1) % len(names)]
        res, say, problems = check(d, a, seeds=a.seeds, want=here, bench=False)
        if res and "test" not in " ".join(problems):
            o = remote(d, {"disassemble": True, "test": list(range(1000, 1000 + a.seeds // 4)), "timeout": 240, "mutate": a.mutate > 0, "blocks": False, "limit": 240, "workers": 1, "mutation_seconds": a.mutate},
                       there, metas[d].get("cores", 1))
            res["second"] = o["host"]
            if o["test"]["code"] or o["test"]["vl16"]:
                problems.append("fails on the second machine: " + (o["test"]["text"] or o["test"]["vl16"])[:1500])
            m = o.get("mutation") or {}
            if "error" in m:
                problems.append(m["error"])
            elif m:
                alive = [k for k, v in m["results"] if v == "pass" and not any(w in k for w in metas[d].get("survivors") or {})]
                res["mutants"] = {"tried": len(m["results"]), "alive": alive}
        return res, problems

    done = {}
    if not a.bench_only:
        with cf.ThreadPoolExecutor(sum(len(h["cores"]) for h in hosts()["hosts"].values()) // 2 + 2) as ex:
            for f in cf.as_completed({ex.submit(tests, k, d): d for k, d in enumerate(todo)}):
                res, problems = f.result()
                done[res["dir"]] = res
                save(res, list(dict.fromkeys(problems)), "full")
                if problems:
                    bad[res["dir"]] = problems
        print(f"tests finished after {time.time() - t0:.0f} s, {len(bad)} with problems", flush=True)
    if not a.nobench:  # one directory at a time on each machine
        def benches(name):
            while queue:
                try:
                    d = queue.pop(0)
                except IndexError:
                    return
                o = remote(d, {"bench": {"time": a.time, "count": a.count}}, name, metas[d].get("cores", 1))["bench"]
                r = STATE / "full" / (slug(d) + ".json")
                res = json.loads(r.read_text()) if r.exists() else {"dir": d, "problems": []}
                res["bench"] = {"host": name, "ns": o["ns"], "clock": o["clock"]}
                r.write_text(json.dumps(res, ensure_ascii=False, indent=1))
        queue = list(todo)
        with cf.ThreadPoolExecutor(len(names)) as ex:
            list(ex.map(benches, names))
        print(f"benchmarks finished after {time.time() - t0:.0f} s", flush=True)
    for d, p in sorted(bad.items()):
        print(f"{d}\n  - " + "\n  - ".join(x[:700] for x in p))
    weak = {d: r["mutants"] for d, r in done.items() if r.get("mutants") and len(r["mutants"]["alive"]) > 0.08 * r["mutants"]["tried"]}
    for d, m in sorted(weak.items()):
        print(f"weak test? {d}: {len(m['alive'])} of {m['tried']} changes unnoticed")
    print("RESULT: " + ("PASS" if not bad else f"{len(bad)} NEED WORK"))
    sys.exit(bool(bad))


def cmd_dis(a):
    for arg in a.dirs:
        d = norm(arg)
        out = remote(d, {"disassemble": True, "symbols": symbols(d, a.official)}, a.host)["disassembly"]
        for name, lines in out.items():
            print(f"=== {name}")
            for off, text in lines.items():
                print(f"{int(off):6x}  {text}")


def cmd_gen(a):
    for arg in a.dirs:
        generate(norm(arg), a.extra)


def cmd_status(a):
    s = {}
    for d in index():
        f = ROOT / d / "opt.json"
        if not f.exists():
            s.setdefault("open", []).append(d)
            continue
        if json.loads(f.read_text())["verdict"] == "keep":
            s.setdefault("kept", []).append(d)
            continue
        rs = [json.loads(p.read_text()) for p in (STATE / x / (slug(d) + ".json") for x in ("results", "full")) if p.exists()]
        r = next((x for x in rs if not x["problems"] and x["sources"] == digest(sources(d))), rs[0] if rs else None)
        s.setdefault("unchecked" if not r else "problems" if r["problems"] else "changed" if r["sources"] != digest(sources(d)) else "replaced", []).append(d)
    print(f"{len(index())} directories: " + ", ".join(f"{len(v)} {k}" for k, v in s.items()))
    for k in ("unchecked", "problems", "changed") + (("open",) if a.open else ()):
        if s.get(k):
            print(f"{k}: " + " ".join(s[k]))


ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
sub = ap.add_subparsers(dest="cmd", required=True)
p = sub.add_parser("show")
p.add_argument("dirs", nargs="+")
p.add_argument("--lines", type=int, default=400)
p.add_argument("--brief", action="store_true")
p = sub.add_parser("new")
p.add_argument("dirs", nargs="+")
p = sub.add_parser("keep")
p.add_argument("dirs", nargs="+")
p.add_argument("--why", required=True)
p.add_argument("--kind", default="measured", choices=("measured", "inspection", "estimate"), help="measured: a candidate or the bound of the hardware was compared; inspection: nothing to optimize; estimate: only the official code was measured, no candidate was written")
p = sub.add_parser("clone")
p.add_argument("src")
p.add_argument("dst")
p.add_argument("rename", nargs="*", help="Old=New, whole identifiers")
p.add_argument("--keep-decl", action="store_true", help="keep the declarations generated for the new directory")
p.add_argument("--force", action="store_true")
p = sub.add_parser("gen")
p.add_argument("dirs", nargs="+")
p.add_argument("--extra", action="append", default=[], help="extra c2plan9.py option")
p = sub.add_parser("dis")
p.add_argument("dirs", nargs="+")
p.add_argument("--official", action="store_true")
p.add_argument("--host", default="")
for c in ("try", "check"):
    p = sub.add_parser(c)
    p.add_argument("dirs", nargs="+")
    p.add_argument("--time", default="10ms" if c == "try" else "20ms", help="benchtime")
    p.add_argument("--count", type=int, default=3 if c == "try" else 5, help="rounds; the smallest value counts")
    p.add_argument("--host", default="")
    if c == "try":
        p.add_argument("--label", default=".", help="regexp for the benchmark labels, e.g. 'n=(8|64)$'")
        p.add_argument("--nobench", action="store_true")
        p.add_argument("--cores", type=int, default=1, help="cores to reserve, for benchmarks with several goroutines")
p = sub.add_parser("full")
p.add_argument("dirs", nargs="*")
p.add_argument("--seeds", type=int, default=64)
p.add_argument("--mutate", type=int, default=20, help="seconds of mutation testing for each directory")
p.add_argument("--time", default="20ms")
p.add_argument("--count", type=int, default=5)
p.add_argument("--nobench", action="store_true")
p.add_argument("--bench-only", action="store_true")
sub.add_parser("status").add_argument("--open", action="store_true")


def main():
    a = ap.parse_args()
    globals()["cmd_" + a.cmd](a)


if __name__ == "__main__":
    main()
