#!/usr/bin/env python3
"""Marks wire fields with an id schema, by file:line:field. usage: ts-mark.py <SCHEMA> <spec-file>
spec line: <path under src/protocol>:<line>:<field>. On that line, `<field>: z.string()`, `<field>: z.string().min(1)`,
`<field>: nonBlank`, or a tuple/array of nonBlank/z.string() becomes the schema."""
import re
import sys

from paths import HERE, REPO
ROOT = REPO + "/packages/orch/src/protocol/"
SCHEMAS = {"AGENT_ID": "ids.ts"}


def main() -> int:
    schema, spec = sys.argv[1], sys.argv[2]
    edits: dict[str, list[tuple[int, str]]] = {}
    for line in open(spec):
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        path, number, field = line.split(":")
        edits.setdefault(path, []).append((int(number), field))
    bad = 0
    for path, marks in edits.items():
        lines = open(ROOT + path).read().split("\n")
        for number, field in marks:
            text = lines[number - 1]
            pattern = re.compile(r"\b" + field + r": (z\.string\(\)\.min\(1\)|z\.string\(\)|nonBlank|z\.tuple\(\[nonBlank, nonBlank\]\)|z\.array\(z\.string\(\)\))")
            found = pattern.search(text)
            if not found:
                print(f"no match {path}:{number}:{field}")
                bad += 1
                continue
            kind = found.group(1)
            if kind.startswith("z.tuple"):
                new = f"z.tuple([{schema}, {schema}])"
            elif kind.startswith("z.array"):
                new = f"z.array({schema})"
            else:
                new = schema
            lines[number - 1] = text[: found.start(1)] + new + text[found.end(1):]
        body = "\n".join(lines)
        if f"import {{ {schema} }}" not in body and not re.search(r"import \{[^}]*\b" + schema + r"\b", body):
            target = SCHEMAS[schema]
            spec_path = "./" + target if path.startswith("shapes/") else "./shapes/" + target
            if path.startswith("output/"):
                spec_path = "../shapes/" + target
            body = f'import {{ {schema} }} from "{spec_path}";\n' + body
        open(ROOT + path, "w").write(body)
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
