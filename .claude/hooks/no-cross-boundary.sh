#!/usr/bin/env bash
# PreToolUse hook (matcher: Bash). Refuses a toolchain run from WSL against a checkout on the
# Windows disk (/mnt/<drive>/...): it crosses the boundary and runs many times slower.
# The same command through PowerShell 7 (pwsh.exe) runs on the side that owns the disk.
# cargo zigbuild stays allowed: CLAUDE.md names it as the way to build garm for Windows.

set -euo pipefail
input="$(cat)"
cmd="$(jq -r '.tool_input.command // empty' <<<"$input")"
cwd="$(jq -r '.cwd // empty' <<<"$input")"
[ -n "$cmd" ] || exit 0

grep -q 'pwsh\.exe' <<<"$cmd" && exit 0
case "$cwd" in /mnt/*) ;; *) grep -q '/mnt/' <<<"$cmd" || exit 0 ;; esac
grep -Eq '(^|[;&|(]|\$\()[[:space:]]*cargo[[:space:]]+zigbuild' <<<"$cmd" && exit 0
grep -Eq '(^|[;&|(]|\$\()[[:space:]]*(go|gofmt|bun|bunx|node|npm|npx|cargo)([[:space:]]|$)' <<<"$cmd" || exit 0

jq -cn '{
  hookSpecificOutput: {
    hookEventName: "PreToolUse",
    permissionDecision: "deny",
    permissionDecisionReason: "Blocked: a toolchain run from WSL against the Windows disk. Run it through PowerShell 7: \"/mnt/c/Program Files/PowerShell/7/pwsh.exe\" -NoProfile -Command \"cd <windows path>; <cmd>\""
  }
}'
