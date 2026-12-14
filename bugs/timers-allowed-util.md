# check:timers fails: util.go keeps 2 sleeps, has 1

`check:timers` says `packages/orch-go/internal/util/util.go: 1 sleep, timers-allowed.json keeps 2`. Lower the entry to 1. The list only shrinks.
