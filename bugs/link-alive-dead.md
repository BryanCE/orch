# The link "alive" request has no caller

`processIsLiveNow` and `HostLinks.processIsLive` were deleted in both languages: nothing called them. The link method they used, `alive` (`src/hosts/link.ts`, Go `Link.Alive` in `internal/hosts/link/link.go`), now has no caller, and neither has the link-protocol request it sends or the handler that answers it on the far host. Delete the method, the request shape in the protocol schema and its handler, in TypeScript and Go, then Bryan regenerates the protocol.
