#!/usr/bin/env bash
# Builds and runs the id tools on the Go module of this checkout.
# run.sh check            -> type errors of the whole module, tests included, to errors.txt
# run.sh retype <rules>   -> retype sites by the rules file
# run.sh sites            -> string-id sites to sites.txt
set -euo pipefail
T="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
C="$(git -C "$T" rev-parse --show-toplevel)/packages/orch-go"
export GOFLAGS=-mod=mod GOPROXY=off
case "$1" in
  check) go -C "$T" build -o "$T/bin/check" ./check && "$T/bin/check" "$C" > "$T/errors.txt" || true; wc -l < "$T/errors.txt" ;;
  retype) go -C "$T" build -o "$T/bin/retype" ./retype && "$T/bin/retype" "$C" "$2" ;;
  sites) go -C "$T" run ./sites "$C" ;;
esac
