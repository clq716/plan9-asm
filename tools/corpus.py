"""Query the general and crypto corpora or verify their indexes without running Go."""

import argparse
import csv
import hashlib
import json
import os
import re
from collections import Counter, defaultdict
from pathlib import Path
from urllib.parse import quote


ROOT = Path(__file__).resolve().parents[1]
DECISIONS = {"ported": "移植", "optimized": "替换", "retained": "保留官方", "unported": "未移植"}
SUMMARY = ("id", "function", "go_package", "projects", "path", "test_path",
           "has_upstream_arm64", "upstream_arm64_status", "upstream_arm64_path",
           "origins_by_package", "comparison_arm64", "arm64_path", "status",
           "reason", "cpu", "metadata", "baseline", "benchmark")


def load(path):
    return json.loads(path.read_text(encoding="utf-8"))


def rows(path):
    with path.open(encoding="utf-8-sig", newline="") as stream:
        return list(csv.DictReader(stream))


def relative(path):
    return Path(os.path.normpath(path)).relative_to(ROOT).as_posix()


def require(condition, message):
    if not condition:
        raise ValueError(str(message))


def official_status(origins):
    """A shared implementation may have different upstream coverage in each package."""
    states = {o["has_upstream_arm64"] for o in origins}
    if states == {True}:
        return True, "all"
    if True in states:
        return True, "partial"
    if states == {False}:
        return False, "none"
    return None, "unknown"


def official_urls(origins):
    """Use the exact source revision. A benchmark copy may belong to a different project."""
    links = []
    for origin in origins:
        if not origin["has_upstream_arm64"]:
            continue
        base = f"https://github.com/{origin['project']}/blob/{origin['commit']}/"
        entries = origin.get("arm64_entries", [])
        if entries:
            links.extend(f"{base}{quote(e['file'])}#L{e['line']}" for e in entries)
        else:
            links.extend(base + quote(path) for path in origin["arm64_files"])
    return list(dict.fromkeys(links))


def match(v, query):
    names = [s.split("（")[0] for s in (v["arm64_function"] or "").split("、")]
    return query in (v["variant"], v["function"], v["logical"], v["group"],
                     v["arm_symbol"], *names, *v.get("merged_ids", []))


def describe(root, v, contexts, project):
    """Present file paths relative to the repository and keep the exact CSV join key."""
    version = root / v["path"]
    entry = root / v["entry_path"]
    target = {"decision": DECISIONS[v["status"]], "status": v["status"], "cpu": v["cpu"]}
    if v["metadata"]:
        target.update(arm64=v["arm64_function"], metadata=relative(root / v["metadata"]),
                      path=relative(root / v["arm64_path"]), baseline=v["baseline"])
    else:
        target["reason"] = v["reason"]
    if v["benchmark"]:
        bm = v["benchmark"]
        target.update(results=relative(root / bm["path"]), directory=bm["directory"], inputs=bm["inputs"])

    origins = [o for o in v["origins_by_package"] if not project or o["project"] == project]
    has_arm, status = official_status(origins)
    # A shared ID may point to a local slice from a different project and symbol.
    local = [o for o in v["origins_by_package"] if o["evidence"] in ("paired", "same_package_reference")]
    show_local = not local or any(o in origins for o in local)
    record = {
        "corpus": "crypto" if root != ROOT else "general",
        "variant": v["variant"], "function": v["function"], "package": v["go_package"],
        "signature": v["signature"], "projects": sorted({o["project"] for o in origins}),
        "group": relative(root / v["bundle_path"]), "entry_path": relative(entry),
        "test_path": relative(root / v["test_path"]), "tag": v["tag"],
        "has_upstream_arm64": has_arm, "upstream_arm64_status": status,
        "origins_by_package": origins, "target": target,
    }
    if has_arm:
        record["upstream_arm64_urls"] = official_urls(origins)
        if show_local and v["upstream_arm64_path"]:
            record["upstream_arm64_path"] = relative(root / v["upstream_arm64_path"])
    if "comparison_arm64" in v:
        ref = v["comparison_arm64"]
        record["comparison_arm64"] = dict(ref, path=relative(root / ref["path"]),
                                          same_project=ref["project"] in record["projects"])
    if (entry / "run_test.go").is_file():
        record["entry_file"] = "run_test.go"
    for arch, info in v["files"].items():
        if arch == "arm64" and not (has_arm and show_local):
            continue
        record[arch] = dict(symbol=info["symbol"], file=relative(version / info["file"]),
                            entry=relative(version / info.get("assembly_entry", info["file"])),
                            interface=relative(version / info["interface"]))
    if "test_note" in v:
        record["test_note"] = v["test_note"]
    if contexts:
        record["test_contexts"] = [
            dict(variant=c["variant"], package=c["go_package"], tag=c["tag"],
                 test_path=relative(root / c["test_path"])) for c in contexts
        ]
    return record


def check_source(root, v):
    version = root / v["path"]
    group = root / v["group_path"]
    require(group == root / "corpus" / v["group"] / Path(v["bundle_path"]).name / "upstream", group)
    require(v["group"] == v["group"].lower(), group)
    for k in ("entry_path", "test_path"):
        d = root / v[k]
        require(d.is_relative_to(group) and any(d.glob("*_test.go")), d)
    require(set(v["files"]) == set(v["category"].split("_")), v["variant"])
    for name in v["go_assembly_includes"]:
        require((version / name).is_file(), version / name)
    for arch, info in v["files"].items():
        body = (version / info["file"]).resolve()
        entry = info.get("assembly_entry", info["file"])
        require(group in body.parents and body.is_file(), body)
        require(not Path(entry).name.startswith(("_", ".")), entry)
        for name in (entry, info["interface"], info.get("original_entry", entry)):
            require((version / name).is_file(), version / name)
        require((version / info.get("include_base", ".")).is_dir(), version)
        yield arch, body, info["symbol"], info["sha256"]


def check_row(v, row):
    for key, label in (("path", "第二轮相对路径"), ("entry_path", "入口相对路径"),
                       ("test_path", "用例所在目录"), ("function", "原函数名"),
                       ("category", "架构"), ("logical", "函数目录"), ("group", "逻辑组"),
                       ("bundle_path", "版本目录"), ("arm64_path", "arm64 目录"),
                       ("status", "状态"), ("upstream_arm64_status", "官方 ARM64"),
                       ("upstream_arm64_path", "官方 ARM64 路径"), ("arm64_function", "arm64 函数"),
                       ("metadata", "元数据"), ("baseline", "对照")):
        require((v[key] or "") == row[label], f"{v['id']}: {label}")
    for key, label in (("projects", "来源项目"), ("merged_ids", "已合并实现 ID"),
                       ("test_context_ids", "附加测试 ID")):
        require(" | ".join(v.get(key, [])) == row[label], f"{v['id']}: {label}")
    for arch, info in v["files"].items():
        require(row[f"{arch} 文件名"] == info["file"], v["id"])
        require(row[f"{arch} 汇编入口"] == info.get("assembly_entry", info["file"]), v["id"])
    require(row["需要的 CPU 特性"].split() == v["cpu"], v["id"])
    require(row["官方 ARM64 源码链接"] == " | ".join(official_urls(v["origins_by_package"])), v["id"])


def check_target(root, v, inputs, row):
    vid = v["id"]
    origins = v["origins_by_package"]
    require(set(v["projects"]) == {o["project"] for o in origins}, vid)
    has_arm, state = official_status(origins)
    require(state == v["upstream_arm64_status"], vid)
    require(v["has_upstream_arm64"] is has_arm, vid)
    for origin in origins:
        if not origin["evidence"].startswith("source_"):
            continue
        require(origin["amd64_entry"]["file"] in origin["amd64_files"], vid)
        require(origin["amd64_entry"]["symbol"] == v["function"], vid)
        require(origin["source_refs"] and origin["review_note"], vid)
        entries = origin.get("arm64_entries", [])
        require(bool(entries) == origin["has_upstream_arm64"], vid)
        require(bool(entries) == (origin["evidence"] == "source_dispatch"), vid)
        require({e["file"] for e in entries} == set(origin.get("arm64_files", [])), vid)
        require(all(e["line"] > 0 and e["symbol"] for e in entries), vid)
    if v["upstream_arm64_path"]:
        require(has_arm and (root / v["upstream_arm64_path"]).is_file(), vid)
    elif has_arm:
        require(any(o.get("arm64_entries") for o in origins), vid)
    if "comparison_arm64" in v:
        ref = v["comparison_arm64"]
        require((root / ref["path"]).is_file() and ref["same_project"] == (ref["project"] in v["projects"]), vid)
    dest = v["arm64_path"]
    require(int(row["测速输入组数"]) == inputs[dest], vid)
    if not dest:
        require(v["status"] == "unported" and not v["metadata"] and not v["benchmark"] and v["reason"], vid)
        return
    require((root / dest).is_relative_to(root / v["bundle_path"] / "arm64"), vid)
    require(Path(v["metadata"]).parent == Path(dest), vid)
    manifest = load(root / v["metadata"])
    require(manifest.get("cpu", []) == v["cpu"], vid)
    for ref in re.findall(r"(?<![\w/])(?:crypto/)?corpus/[\w./-]+", manifest["source"], re.ASCII):
        require((root / ref.rstrip(".")).exists(), f"{vid}: {ref}")
    if v["category"] == "amd64":
        require(v["status"] == "ported" and vid in manifest["amd64"], vid)
        source = manifest["source"]
        if source == "written for this port":
            source = "为本仓库新写"
        require(row["来源与许可证"] == source, vid)
        if "cloned_from" in manifest:
            require((root / manifest["cloned_from"] / "port.json").is_file(), vid)
    else:
        expected = "optimized" if manifest["verdict"] == "replace" else "retained"
        require(v["status"] == expected and vid in manifest["variants"], vid)
        if expected == "retained":
            require(manifest["source"] == v["test_path"], vid)
    require(bool(inputs[dest]) == (v["status"] in ("ported", "optimized")), vid)
    expected = dict(path="results.csv", directory=dest, inputs=inputs[dest]) if inputs[dest] else None
    require(v["benchmark"] == expected, vid)


def check(root, data, contexts):
    tree = root / "corpus"
    index_rows = rows(root / "index.csv")
    index = {r["实现 ID"]: r for r in index_rows}
    variants = data["variants"]
    require(len(index) == len(index_rows) == len(variants), root)
    require(set(index) == {v["variant"] for v in variants} and set(contexts) <= index.keys(), root)
    results = rows(root / "results.csv")
    inputs = Counter(r["目录"] for r in results)
    require(len({(r["目录"], r["输入"]) for r in results}) == len(results), "duplicate input")
    bodies, bundles, targets = defaultdict(set), defaultdict(list), defaultdict(list)
    for v in variants:
        vid = v["variant"]
        require(v["id"] == vid, vid)
        check_row(v, index[vid])
        check_target(root, v, inputs, index[vid])
        bundles[root / v["bundle_path"] / "meta.json"].append({k: v[k] for k in SUMMARY if k in v})
        if v["metadata"]:
            targets[root / v["metadata"]].append(vid)
        for key in check_source(root, v):
            bodies[key].add(vid)
        require(Counter(c["variant"] for c in contexts[vid]) == Counter(v.get("test_context_ids", [])), vid)
        for context in contexts[vid]:
            require(context["variant"] in v["merged_ids"], vid)
            for key in check_source(root, context):
                require(vid in bodies[key], key)
    require(set(tree.glob("*/*/meta.json")) == bundles.keys(), "bundle paths")
    for path, group in bundles.items():
        meta = load(path)
        require(meta["group"] == path.parent.parent.name and meta["variants"] == group, path)
    require({p for name in ("port.json", "opt.json") for p in tree.rglob(name)} == targets.keys(), "target paths")
    for path, ids in targets.items():
        require(Counter(load(path)["amd64" if path.name == "port.json" else "variants"]) == Counter(ids), path)
    measured = {v["arm64_path"]: (v["status"], v["baseline"])
                for v in variants if v["benchmark"]}
    require(set(inputs) == measured.keys(), "orphan results")
    for row in results:
        item = row["目录"]
        require((row["状态"], row["对照"]) == measured[item], item)
    assembly = rows(root / "assemblies.csv")
    for row in assembly:
        path = root / row["正文路径"]
        key = (row["架构"], path.resolve(), row["符号"], row["SHA256"])
        require((root / row["头文件搜索目录"]).is_dir(), path)
        require(hashlib.sha256(path.read_bytes()).hexdigest() == row["SHA256"], path)
        require(bodies.pop(key, None) == set(row["保留实现 ID"].split(" | ")), path)
    require(not bodies, "unindexed bodies")
    for row in rows(root / "direct-tests.csv"):
        origin = index[row["实现 ID"]]
        require(row["独立用例目录"] == origin["用例所在目录"]
                and origin["直接测试或基准关联"] == "True", row["实现 ID"])
        for key in ("函数目录", "原版本目录"):
            require((root / row[key]).is_dir(), row[key])
    for path in tree.rglob("testdata/sources.json"):
        doc = load(path)
        require(root / doc["directory"] == path.parent.parent, path)
        for impl in doc["implementations"]:
            require(impl["implementation_id"] in index, path)
            for obj in impl["records"] + impl["originals"]:
                file = root / (obj.get("target") or obj["path"])
                content = file.read_bytes()
                require(len(content) == obj.get("size", len(content))
                        and hashlib.sha256(content).hexdigest() == obj["sha256"], file)
    stats = dict(groups=len({v["group"] for v in variants}), bundles=len(bundles),
                 implementations=len(variants), status=dict(Counter(v["status"] for v in variants)),
                 upstream_arm64=dict(Counter(v["upstream_arm64_status"] for v in variants)),
                 arm64_directories=len(targets), benchmark_inputs=len(results), bodies=len(assembly))
    stats["upstream_arm64"].setdefault("unknown", 0)
    require(load(root / "statistics.json")["layout"] == stats, "statistics.json")
    paths = {}
    for path in tree.rglob("*"):
        old = paths.setdefault(str(path).casefold(), path)
        require(old == path, f"case collision: {old} and {path}")
    print(data["corpus"], json.dumps(stats, ensure_ascii=False))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("query", nargs="?", help="implementation ID, function or lowercase group")
    parser.add_argument("--project", help="exact upstream owner/project")
    parser.add_argument("--check", action="store_true", help="check paths, hashes and joins only")
    args = parser.parse_args()
    if bool(args.query) == args.check or (args.project and args.check):
        parser.error("specify a name, an ID or --check")
    found = False
    seen = set()
    for root in (ROOT, ROOT / "crypto"):
        data = load(root / "index.json")
        contexts = defaultdict(list)
        for context in data["test_contexts"]:
            contexts[context["implementation_id"]].append(context)
        if args.check:
            for v in data["variants"]:
                for vid in (v["variant"], *v.get("merged_ids", [])):
                    require(vid not in seen, f"duplicate ID: {vid}")
                    seen.add(vid)
            check(root, data, contexts)
            continue
        for v in data["variants"]:
            if match(v, args.query) and (not args.project or args.project in v["projects"]):
                found = True
                print(json.dumps(describe(root, v, contexts[v["variant"]], args.project), ensure_ascii=False))
    if not args.check and not found:
        parser.exit(1, f"No match: {args.query}\n")


if __name__ == "__main__":
    main()
