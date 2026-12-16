#!/usr/bin/env bash
# run.sh <module dir> [-n] [-hand]: rewrites pointer-to-basic struct fields to orchd.Optional[T] in the module.
# -n = dry run: print counts and write the residual list only. -hand = skip fields declared in *.gen.go. Residual list: residual.txt next to this script.
set -euo pipefail
T="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export GOFLAGS="-mod=mod -p=6" GOPROXY=off GOMAXPROCS=6
nice -n 10 go -C "$T" build -o "$T/bin/opt" ./opt
nice -n 10 "$T/bin/opt" "$1" "$T/residual.txt" "${@:2}"
