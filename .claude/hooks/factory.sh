#!/usr/bin/env bash
# The hooks of the job factory (go-port/factory/f.py): PreToolUse, SessionStart and Stop.
# The factory goes away with its job; then this hook does nothing.
factory="$CLAUDE_PROJECT_DIR/go-port/factory/f.py"
[ -f "$factory" ] || exit 0
exec python3 "$factory" hook "$1"
