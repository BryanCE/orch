# K3 index and repair-screen

## runSettingsEditor
TS `packages/orch/src/settings/shell/index.ts:10`   Go `packages/orch-go/internal/settings/shell/index.go:14`

Flow: TS enters the alternate screen, repairs the global settings file, initializes the session from loaded entries, then loops through browse and edit until quit (`index.ts:11-30`). Go opens/restores the terminal, enters/leaves the alternate screen, repairs, loads entries, initializes the session, then runs its browse/edit loop (`index.go:15-51`).

Prompts, in order: repair screen, then browse and edit delegated to `browseOnce` / `editFocused` (`index.ts:13,26,29`); Go `RepairSettingsFile`, then `BrowseOnce` / `EditFocused` (`index.go:28,47-50`). Repair prompt details are under `repairSettingsFile` below. The delegated browse/edit prompt sequences are implemented outside this K3 section.

Writes: repair-screen writes are listed below. `runSettingsEditor` itself makes no settings write (`index.ts:10-34`; `index.go:14-52`).

Ends: TS returns when repair declines or browsing quits, otherwise loops until `session.quit`; `finally` exits the alternate screen (`index.ts:13,25-33`). Go returns the repair/load/loop error, or nil when repair declines, browse quits, or the loop finishes; defers restore terminal and alternate screen (`index.go:15-30,32-51`).

Differences: Go explicitly opens/restores terminal (`index.go:15-24`); TS uses process stdout directly and does not open a terminal here (`index.ts:11,32`). Go reports errors from terminal open, load, repair and editor loop (`index.go:15-17,28-34,47-51`); TS function has no error result (`index.ts:10`).

Terminal reach: TS `index.ts:11,32`; Go `index.go:6,15-26` (`os.Stdout`), `ask.go:17-18,34,50-52,57-60` (`Console`).

## repairSettingsFile
TS `packages/orch/src/settings/shell/repair-screen.ts:53`   Go `packages/orch-go/internal/settings/shell/repair-screen.go:93`

Prompts: TS creates a raw `Prompt` for each repair pass (`repair-screen.ts:16,26-28,39`); Go calls `runPrompt`, backed by `tui.Run` (`repair-screen.go:57,60-76`; `ask.go:36-45`). Frame is the repair screen with file, defects, choices, focus and status (`repair-screen.ts:19-27`; `repair-screen.go:29-52,60-63`).

Keys: TS Return submits and Escape cancels (`repair-screen.ts:29-30,39-40`); Go Return submits, while `runPrompt` treats Escape and ctrl+c as cancellation (`repair-screen.go:64-66`; `ask.go:36-39`). Both clear status on other keys, move focus up/down, and map r/s/d/l to rename/set/drop/leave (`repair-screen.ts:13,31-38`; `repair-screen.go:14-20,67-75`). Arrow movement and choices go through the repair reducer (`repair-screen.ts:32-37`; `repair-screen.go:68-74`).

Writes: after a pass with planned repairs, TS calls `layers.save(() => applySettingsRepairs(...))` (`repair-screen.ts:62-69`); Go calls `layers.Save(ctx, ...ApplySettingsRepairs...)` (`repair-screen.go:109-119`).

Ends: no defects returns true (`repair-screen.ts:58-60`; `repair-screen.go:97-101`). Cancel/Escape returns false (`repair-screen.ts:61`; `repair-screen.go:106-108`). No selected repairs sets status to `nothing chosen yet - r/s/d picks a fix for the focused key, esc leaves the file untouched` and retries (`repair-screen.ts:62-65`; `repair-screen.go:109-113`). Successful write sets status `applied N repair(s)` and retries; write failure displays the error and retries (`repair-screen.ts:67-72`; `repair-screen.go:115-125`). Go also returns errors from prompt/frame processing (`repair-screen.go:77-83`); TS's prompt/write failures do not escape the function (`repair-screen.ts:39-40,67-72`).

Differences: TS recognizes Escape in its key listener as a no-op before prompt cancellation (`repair-screen.ts:29-30`); Go delegates Escape and ctrl+c cancellation to `runPrompt` (`repair-screen.go:60-66`; `ask.go:36-45`). Go propagates prompt/frame errors (`repair-screen.go:77-83`); TS has no error return (`repair-screen.ts:16,53`).

Terminal reach: TS `repair-screen.ts:18,27` (`process.stdout`); Go `repair-screen.go:59-62` calls `clearScreen` / `terminalSize`, which reach `Console` at `ask.go:17-18,34,50-52,57-60`.
