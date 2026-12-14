# D6: one module for each repeated step in herdr, agent reads, the daemon link and pane verbs

Paths are under `packages/orch-go/`. Line numbers are from the current tree; find each site by its function name when it has moved.

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them. orch's own verify step runs `bunx oxlint`, which finds no TypeScript in a Go-only edit and says `No files found to lint`: that is not a block, report `done`.

## T1 the plexer list cache and herdr's list readers
Edit `internal/backends/shared-cli.go`, after `FindFreshCacheEntry`, add (imports `encoding/json`, `time`, and `github.com/BryanCE/orch/packages/orch-go/internal/config` as the other backends files import it):
```go
// CachedRead answers args from cache while its entry is younger than the plexer list cache, and
// otherwise calls read and caches what it returns. An error from read caches nothing.
func CachedRead(cache map[string]CliCacheEntry, now func() time.Time, args []string, read func() (json.RawMessage, error)) (json.RawMessage, error) {
	lookup := FindFreshCacheEntry(float64(now().UnixMilli()), cache, args, float64(config.PlexerTimeouts.ListCacheMs))
	if lookup.Kind == "hit" {
		cached, _ := lookup.Value.(json.RawMessage)
		return cached, nil
	}
	value, err := read()
	if err != nil {
		return nil, err
	}
	cache[lookup.Key] = CliCacheEntry{At: float64(now().UnixMilli()), Value: value}
	return value, nil
}
```
Edit `internal/backends/herdr/cli.go`:
- `cli.herdr` (L94): its body becomes `return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) { ... })`, the closure holding the executor call, the error, and the unmarshal, returning `value, nil`.
- Add, after `cli.herdr`:
```go
// list runs a herdr read and decodes its unwrapped result as T. A reply that does not decode, or
// that complete rejects, is "herdr <args> answered an unexpected shape".
func list[T any](c *cli, args []string, complete func(T) bool) (T, error) {
	var value T
	raw, err := c.herdr(args, types.RetryPolicy{})
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(unwrapResult(raw), &value); err != nil || !complete(value) {
		return value, fmt.Errorf("herdr %s answered an unexpected shape", strings.Join(args, " "))
	}
	return value, nil
}
```
- `Panes`, `Names`, `Tabs`, `ShownPanes` each open with one `list` call in place of their herdr call and unmarshal, with complete as each one's current nil test. `Panes`: `value, err := list(c, []string{"pane", "list"}, func(v PaneListReply) bool { return v.Panes != nil })`, then `if err != nil { return nil, err }`. The rest of each body stays.
Edit `internal/backends/orca/cli.go`:
- `cli.read` (L153): its body becomes `return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) { ... })`, the closure holding the executor call, the error and the envelope, returning `result, nil`.
Verify: internal/backends/shared-cli.go internal/backends/herdr/cli.go internal/backends/orca/cli.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 one decoder for the found-or-missing lookups
Edit `internal/types/agent-read.go`:
- Add, after `lookupKind`:
```go
// decodeLookup decodes raw, a lookup named name whose kind is "found" or "missing", as F or M and
// gives it as L. found also checks a decoded F.
func decodeLookup[L, F, M any](raw json.RawMessage, name string, found func(F) (L, error), missing func(M) L) (L, error) {
	var none L
	kind, err := lookupKind(raw, name)
	if err != nil {
		return none, err
	}
	switch kind {
	case "found":
		var value F
		if err := json.Unmarshal(raw, &value); err != nil {
			return none, fmt.Errorf("malformed found %s: %w", name, err)
		}
		return found(value)
	case "missing":
		var value M
		if err := json.Unmarshal(raw, &value); err != nil {
			return none, fmt.Errorf("malformed missing %s: %w", name, err)
		}
		return missing(value), nil
	}
	return none, fmt.Errorf("unknown %s kind %q", name, kind)
}
```
- `ParseResultLookup` body becomes one `return decodeLookup(raw, "result lookup", func(found FoundResultLookup) (ResultLookup, error) { ... }, func(missing MissingResultLookup) ResultLookup { return missing })`, the found func holding the `found.Source.Valid()` check and its error, then `return found, nil`.
- `ParseTailLookup` and `ParseSessionLookup` the same, named "tail lookup" and "session lookup", their found func `return found, nil`.
- Check the screen lookup parser below them (it has `ScreenLookupKindFound`): when it is the same found-or-missing shape, it goes through `decodeLookup` too; when it is not, leave it and name it in your report.
Verify: internal/types/agent-read.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 the daemon link's send, and codex's content text
Edit `internal/agent/daemon-client.go`:
- Add, after `post` (L469):
```go
// send sends method's params on the persistent link, and over a fresh request when the link does
// not answer. It reports whether orchd answered.
func (d *DaemonLink) send(ctx context.Context, method types.RpcMethod, params any) (bool, error) {
	data, err := json.Marshal(params)
	if err != nil {
		return false, err
	}
	if _, err := d.requestOnLink(ctx, string(method), data); err == nil {
		return true, nil
	}
	return d.post(ctx, method, json.RawMessage(data))
}
```
- `PostAck`: `return d.send(ctx, "ack", struct{ ID string `json:"id"` }{ID: id})`.
- `PostQuestion`: `_, err := d.send(ctx, "question", notice)`, then `return err`.
- `ReportStatus` and `ReportResult`: one `return d.send(ctx, "report-status", struct{...}{...})` each, the struct literal as it is now.
Edit `internal/extensions/codex/events.go`:
- Delete `contentText` (L122) and `textValue` (L99) when nothing else calls it. Each `contentText(` call becomes `shared.ContentText(`, importing `github.com/BryanCE/orch/packages/orch-go/internal/shared` when it is missing. `shared.ContentText` in `internal/shared/transcript.go` is the same function: trimmed string, joined list parts, the first of text, output_text, output-text, content.
Verify: internal/agent/daemon-client.go internal/extensions/codex/events.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 the pane verbs ask who the caller is in one place
Edit `internal/commands/verbs/panes.go`:
- `actOnPane` (L227) signature becomes `func actOnPane(ctx context.Context, services types.Services, options paneOptions, action map[string]any) (*actedPane, error)`. Its body opens with `self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))` and returns the error, and reads `options.target`, `options.steal`, `options.json` where it read `target`, `steal`, `jsonOut`.
- `CmdKeys` (L269), `CmdFocus` (L574), `CmdZoom` (L623), and the move verb (L688): delete their `self, err := commands.WhoAmI(...)` block, and call `actOnPane(ctx, services, options, <the action map as now>)`. The `self` at L139 to L151 is another verb's: leave it.
Verify: internal/commands/verbs/panes.go
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
