# TestHeldCapacityParity: Go counts no members

`go test ./internal/daemon/server -run TestHeldCapacityParity`: TypeScript counts `membersBySpace.lead.null = 1`, Go returns an empty `membersBySpace`. The capacity cache reads the presence book; check whether the book refactor (`NewBook(handle, orchDir, ...)`) lost the seeded agent.
