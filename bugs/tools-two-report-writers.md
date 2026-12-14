# tools/ write report lines two ways

`tools/gate/gate.go` added `say()` as the one owner for a report line, but 31 `fmt.Fprintf(out, ...)` calls remain in `tools/`. Move every caller to `say` and delete the direct writes. Another session owns `tools/` now.
