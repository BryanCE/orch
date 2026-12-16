#!/usr/bin/env bash
# Lands the checkout over and over: each round is one full check and, when it passes, one commit of what
# it checked. A refused round prints its findings; the next round lands their fixes.
cd "$(dirname "$0")/../.." || exit 1
while true; do
  subject=$(sed -n 's/^subject: //p' go-port/todo.md)
  python3 go-port/factory/f.py save 2>&1 | tail -1 | sed "s/^/$(date +%H:%M:%S) save: /"
  if [ -n "$(git status --porcelain -- packages go-port/todo.md)" ]; then
    echo "$(date +%H:%M:%S) landing $subject"
    python3 go-port/factory/f.py land "$subject" 2>&1 | grep -E "^(LANDED|REFUSED|NOT AT THE GATE|  check:|check:)" | head -12
  fi
  sleep 20
done
