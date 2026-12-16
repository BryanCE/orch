#!/usr/bin/env bash
# Every cycle: lower each guard baseline to its real count and commit the checkout, so the page moves with the code.
cd "$(dirname "$0")/../.." || exit 1
while true; do
  python3 go-port/factory/f.py save 2>&1 | tail -1 | sed "s/^/$(date +%H:%M:%S) save: /"
  grep -oE "<b>[0-9.]+%</b>" go-port/factory/report.html | head -1 | sed "s/^/$(date +%H:%M:%S) page: /"
  sleep 60
done
