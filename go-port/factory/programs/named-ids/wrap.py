#!/usr/bin/env python3
"""Wraps the expression at each given error position in string(...).
usage: wrap.py <spec>; spec line: path:line:col (positions as errors.txt prints them, before any edit).
Positions in one line are applied right to left so earlier columns stay valid."""
import collections
import re
import sys

from paths import HERE, REPO
CELL = REPO + "/packages/orch-go/"
ERRORS = HERE + "/errors.txt"


def expression_at(errors: dict, key: str) -> str:
    message = errors[key]
    found = re.match(r"(?:cannot use |invalid operation: )(.+?) \((?:variable|value) of", message)
    return found.group(1) if found else ""


def main() -> int:
    errors = {}
    for line in open(ERRORS):
        if "\t" in line and not line.startswith("\t"):
            loc, message = line.rstrip("\n").split("\t", 1)
            errors[loc] = message
    by_file = collections.defaultdict(list)
    for spec in open(sys.argv[1]):
        spec = spec.strip()
        if not spec:
            continue
        expr = sys.argv[2] if len(sys.argv) > 2 and False else None
        path, line, col = spec.rsplit(":", 2)
        by_file[path].append((int(line), int(col), spec))
    bad = 0
    for path, sites in by_file.items():
        lines = open(CELL + path).read().split("\n")
        for line, col, spec in sorted(sites, key=lambda s: (s[0], -s[1])):
            expr = expression_at(errors, spec)
            text = lines[line - 1]
            start = col - 1
            if not expr or text[start:start + len(expr)] != expr:
                print(f"no match {spec}: {expr!r} vs {text[start:start + 40]!r}")
                bad += 1
                continue
            lines[line - 1] = text[:start] + "string(" + expr + ")" + text[start + len(expr):]
        open(CELL + path, "w").write("\n".join(lines))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
