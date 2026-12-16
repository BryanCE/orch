#!/usr/bin/env bash
# Prints retype rules for module params and fields of plain string that receive an AgentId.
set -euo pipefail
T="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
C="$(git -C "$T" rev-parse --show-toplevel)/packages/orch-go"
export GOFLAGS=-mod=mod GOPROXY=off PROPAGATE=1
go -C "$T" build -o "$T/bin/check" ./check
"$T/bin/check" "$C" | grep "^RULE" | cut -f2- > "$T/prop.rules" || true
wc -l < "$T/prop.rules"
