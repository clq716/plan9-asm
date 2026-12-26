"""Path lookup for the two development tools. All stored paths are partition-relative."""

import json
from collections import defaultdict
from pathlib import Path


class Corpus:
    def __init__(self, root, kind):
        self.root = root
        self.by_test = defaultdict(list)
        self.by_target = {}
        self.aliases = defaultdict(set)
        variants = json.loads((root / "index.json").read_text(encoding="utf-8"))["variants"]
        for v in variants:
            target = v["arm64_path"]
            if not target or not v["metadata"].endswith("/" + kind + ".json"):
                continue
            test = v["test_path"]
            group = self.by_test[test]
            group.append(v)
            if self.by_target.setdefault(target, (test, group))[0] != test:
                raise ValueError(f"{target}: multiple source packages")
            for alias in (target, test, v["variant"], v["group"], v["function"], v["logical"],
                          v["group_path"], v["bundle_path"], v["path"], *v.get("merged_ids", [])):
                self.aliases[alias].add(target)

    def resolve(self, arg):
        value = str(Path(arg))
        if value not in self.aliases:
            path = Path(value).resolve()
            if path.is_relative_to(self.root):
                value = str(path.relative_to(self.root))
        # A package can also be the parent of other versions (e.g. Sum64).
        # Prefer an exact test directory over a function-group alias.
        if value in self.by_test:
            return self.by_test[value][0]["arm64_path"]
        if value in self.by_target:
            return value
        choices = self.aliases.get(value, set())
        if len(choices) == 1:
            return next(iter(choices))
        if choices:
            raise SystemExit(f"{arg}: choose one of " + " ".join(sorted(choices)))
        raise SystemExit(f"{arg}: no matching target in {self.root / 'index.json'}")
