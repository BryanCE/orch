#!/usr/bin/env bash
# errs.sh <dir>... : the type errors of the whole Go module (tests included) that sit in the named dirs, one per line.
set -uo pipefail
T="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT="$(mktemp)"; trap 'rm -f "$OUT"' EXIT
"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\go-port\factory\programs\named-ids; \$env:GOFLAGS='-mod=mod'; \$env:GOPROXY='off'; go run ./check C:\dev\personal\orch\packages\orch-go" \
  | tr -d '\r' | sed 's#\\#/#g; s#C:/dev/personal/orch/packages/orch-go/##' > "$OUT"
# A dir matches the files directly in it; a .go path matches that one file.
pattern="^($(for arg in "$@"; do case "$arg" in *.go) printf '%s|' "$arg" ;; *) printf '%s/[^/]*|' "$arg" ;; esac; done | sed 's/|$//')):"
grep -E "$pattern" "$OUT"
echo "errors in these dirs: $(grep -cE "$pattern" "$OUT")"
