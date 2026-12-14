# PK2 — backend role wrappers

Each wrapper below is a small value implementing the named role; the methods delegate to the backend CLI or helper. Method evidence is in `packages/orch-go/internal/backends/<backend>/index.go`.

## herdr

| Wrapper | Role | Methods and lines |
|---|---|---|
| `herdrVersion` | `VersionRole` | `Installed` 217; `Supported` 222 |
| `herdrServer` | `ServerInfoRole` | `Running` 230 |
| `herdrIdentity` | `EnvironmentIdentityRole` | `Current` 244 |
| `herdrAgentInput` | `AgentInputRole` | `Shell` 256; `Submit` 259; `SendKeys` 266; `Focus` 274 |
| `herdrForeground` | `ForegroundRole` | `Read` 282 |
| `herdrPlacement` | `PlacementRole` | `Open` 322; `Close` 352 |
| `herdrCommandPlacement` | `CommandPlacementRole` | `Open` 363 |
| `herdrPlacementInventory` | `PlacementInventoryRole` | `Current` 391; `List` 404; `CoordinateOf` 409 |
| `herdrScreen` | `ScreenRole` | `Read` 417 |
| `herdrZoom` | `ZoomRole` | `SetZoom` 425 |
| `herdrLabel` | `LabelRole` | `SetLabel` 433 |
| `herdrAgentNaming` | `AgentNamingRole` | `RenameAgent` 441 |
| `herdrGroupHome` | `GroupHomeRole` | `List` 449; `Create` 462; `Rename` 478; `Close` 483; `Focus` 488; `Move` 494 |
| `herdrGroupLayout` | `GroupLayoutRole` | `Read` 544 |
| `herdrSpaceHome` | `SpaceHomeRole` | `List` 577; `Create` 592; `Rename` 598; `Close` 604; `Focus` 609 |

Full wrapper (`herdrAgentInput`, `index.go:253-277`):

```go
type herdrAgentInput struct{ herdr *HerdrBackend }

// Shell is the posix dialect: a herdr pane runs bash.
func (r herdrAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit runs the text in the pane. A gone pane is reported as gone.
func (r herdrAgentInput) Submit(ctx context.Context, handle herdrHandle, text string) error {
    return reportGoneHandle(handle, func() error {
        return r.herdr.cli.Ack([]string{"pane", "run", string(handle), text}, nil, &HerdrInputRetry)
    })
}

// SendKeys sends the keys to the pane. A gone pane is reported as gone.
func (r herdrAgentInput) SendKeys(ctx context.Context, handle herdrHandle, keys []string) error {
    args := append([]string{"pane", "send-keys", string(handle)}, keys...)
    return reportGoneHandle(handle, func() error {
        return r.herdr.cli.Ack(args, nil, &HerdrInputRetry)
    })
}

// Focus focuses the pane's agent.
func (r herdrAgentInput) Focus(ctx context.Context, handle herdrHandle) error {
    return r.herdr.cli.Ack([]string{"agent", "focus", string(handle)}, nil, nil)
}
```

## orca

| Wrapper | Role | Methods and lines |
|---|---|---|
| `orcaIdentity` | `EnvironmentIdentityRole` | `Current` 507 |
| `orcaVersion` | `VersionRole` | `Installed` 519; `Supported` 527 |
| `orcaServerInfo` | `ServerInfoRole` | `Running` 533 |
| `orcaAgentInput` | `AgentInputRole` | `Shell` 551; `Submit` 554; `SendKeys` 563; `Focus` 580 |
| `orcaForeground` | `ForegroundRole` | `Read` 592 |
| `orcaPlacement` | `PlacementRole` | `Open` 612; `Close` 643 |
| `orcaCommandPlacement` | `CommandPlacementRole` | `Open` 654 |
| `orcaPlacementInventory` | `PlacementInventoryRole` | `Current` 687; `List` 700; `CoordinateOf` 725 |
| `orcaScreen` | `ScreenRole` | `Read` 746 |
| `orcaLabel` | `LabelRole` | `SetLabel` 768 |
| `orcaGroupHome` | `GroupHomeRole` | `List` 779; `Create` 804; `Rename` 828; `Close` 835; `Focus` 843; `Move` 861 |
| `orcaGroupLayout` | `GroupLayoutRole` | `Read` 870 |

## tmux

| Wrapper | Role | Methods and lines |
|---|---|---|
| `tmuxIdentity` | `EnvironmentIdentityRole` | `Current` 357 |
| `tmuxAgentInput` | `AgentInputRole` | `Shell` 369; `Submit` 372; `SendKeys` 381; `Focus` 391 |
| `tmuxForeground` | `ForegroundRole` | `Read` 403 |
| `tmuxPlacement` | `PlacementRole` | `Open` 411; `Close` 427 |
| `tmuxCommandPlacement` | `CommandPlacementRole` | `Open` 440 |
| `tmuxPlacementInventory` | `PlacementInventoryRole` | `Current` 467; `List` 477; `CoordinateOf` 504 |
| `tmuxScreen` | `ScreenRole` | `Read` 512 |
| `tmuxLabel` | `LabelRole` | `SetLabel` 520 |
| `tmuxAgentNaming` | `AgentNamingRole` | `RenameAgent` 531 |
| `tmuxGroupHome` | `GroupHomeRole` | `List` 542; `Create` 552; `Rename` 579; `Close` 585; `Focus` 591; `Move` 597 |
| `tmuxGroupLayout` | `GroupLayoutRole` | `Read` 621 |
| `tmuxSpaceHome` | `SpaceHomeRole` | `List` 635; `Create` 650; `Rename` 667; `Close` 673; `Focus` 680 |

## TypeScript roles and erased registry

`packages/orch/src/backends/tmux/index.ts` declares roles as object-valued properties implementing imported role interfaces: `identity: EnvironmentIdentityRole` (lines 86-88); `agentInput: AgentInputRole<TmuxHandle>` (92-108); `foreground: ForegroundRole<TmuxHandle>` (114-121); `placement: PlacementRole<TmuxHandle>` (122-136); `commandPlacement: CommandPlacementRole<TmuxHandle>` (138-151); `placementInventory: PlacementInventoryRole<TmuxHandle>` (152-169); `screen`, `zooming`, `labeling`, `agentNaming`, `groupHome`, `groupLayout`, and `spaceHome` appear as fields later in the file. Absent capabilities are explicit `null` values (e.g. `handleLookup`, `logPruning`, `versionInfo`, `serverInfo`, `relaunching`).

`packages/orch-go/internal/backends/registry/erased.go:1-8` describes registered backends as generic over their own handle while exposing a common erased handle. The role adapters (`erased.go:57-...`) wrap a typed role, convert incoming `types.BackendHandle` back to its backend-specific `Handle`, delegate the operation, then erase returned handles. Optional roles remain nil when the backend role is nil.

## Nullable pointer idiom

- Orca `index.go:465-471`: nil-check the `*types.BackendHandle`, assert the dereferenced interface to `types.PlacedHandle`, return the copied local `placed` and success flag.
- Herdr `index.go:...`: the analogous `placedHandleOf` nil-check/type assertion/copy (same implementation as Orca; see `placedHandleOf` adjacent to `herdrEnv`, around lines 190-200).
- `adapters/claude.go:70-90`: no matching nullable-pointer unpack/copy/address-again pattern found in the inspected range.
- Existing general helper: `internal/backends/registry/erased.go:36-44`, `handlePtrOf`, unwraps an optional erased pointer, converts its value, then takes the address of the converted local; `erasedPtr` at 47-53 performs the reverse conversion.

Not checked: complete tmux role-property line references after the excerpted file range; the Claude adapter pointer idiom was not located in the requested range.