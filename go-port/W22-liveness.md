# W22: one liveness function

`pidAlive` in `util` is the one function that says if a process is alive, in TypeScript and in Go. A zombie is dead.
Shapes every task builds against:
- TypeScript, `packages/orch/src/util.ts`: `export function pidAlive(pid: number): boolean` and `export function linuxStatFields(pid: number): string[] | undefined`.
- Go, `packages/orch-go/internal/util`: `func PIDAlive(pid int) bool` and `func LinuxStatFields(pid int) ([]string, bool)`.

## T1 TypeScript: util owns liveness
Edit packages/orch/src/util.ts:
- Directly above the doc comment of `pidAlive`, add:
```ts
/** Fields after the command name in /proc/<pid>/stat, or undefined where there is no such file. */
export function linuxStatFields(pid: number): string[] | undefined {
  try {
    const stat = readFileSync(`/proc/${pid}/stat`, "utf8");
    const closingParen = stat.lastIndexOf(")");
    if (closingParen < 0) return undefined;
    return stat.slice(closingParen + 2).trim().split(/\s+/);
  } catch {
    return undefined;
  }
}
```
- Replace the whole function `pidAlive` (keep its doc comment) with:
```ts
export function pidAlive(pid: number): boolean {
  if (!Number.isInteger(pid) || pid <= 0) return false;
  try {
    process.kill(pid, 0);
  } catch (error: unknown) {
    // EPERM means the process exists but belongs to another user.
    return errnoCode(error) === "EPERM";
  }
  // A zombie has exited: it keeps its pid until its parent reaps it.
  return linuxStatFields(pid)?.[0] !== "Z";
}
```
Edit packages/orch/src/process-identity.ts:
- Delete the whole function `processIsAlive`.
- Delete the local function `linuxStatFields` and its doc comment.
- Import `linuxStatFields` and `pidAlive` from `./util.ts`. Drop `errnoCode` and `hostOs` from the imports if the file no longer uses them.
- In `OS_PROBE`, write `isAlive: pidAlive`.
Verify: packages/orch/src/util.ts packages/orch/src/process-identity.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 TypeScript: callers and tests use pidAlive
`processIsAlive` no longer exists in `src/process-identity.ts`. `pidAlive(pid: number): boolean` is exported from `src/util.ts`.
Edit packages/orch/src/backends/process.ts:
- Remove `processIsAlive` from the import of `../process-identity.ts`. Import `pidAlive` from `../util.ts`.
- Write `this.alive = deps.isAlive ?? pidAlive;`.
Edit packages/orch/src/daemon/client/process.ts:
- Remove `processIsAlive` from the import of `../../process-identity.ts`. Import `pidAlive` from `../../util.ts`.
- Replace each of the five calls `processIsAlive(` with `pidAlive(`.
Edit packages/orch/test/close-always.test.ts:
- Import `pidAlive` from `../src/util.ts` and drop `processIsAlive` from the import of `../src/process-identity.ts`. Write `expect(pidAlive(pid)).toBe(true);`.
Edit packages/orch/scripts/parity/process-identity.ts:
- Drop `processIsAlive` from the import. Add `import { pidAlive } from "../../src/util.ts";`. Replace the first call with `call("pidAlive", pidAlive, pid),`.
Edit packages/orch/test/pid-liveness.test.ts:
- Rename the test "non-positive and non-numeric pids are rejected without signalling" to "non-positive and non-integer pids are rejected without signalling". In it, replace the two lines `expect(pidAlive("123")).toBe(false);` and `expect(pidAlive(undefined)).toBe(false);` with the one line `expect(pidAlive(1.5)).toBe(false);`.
- Add `import { spawn } from "node:child_process";` and add `linuxStatFields` to the import from `../src/util.ts`. Add this test as the last one in the `describe`:
```ts
  test.skipIf(process.platform !== "linux")("a zombie is dead", async () => {
    // The shell starts a child that exits at once, then becomes a sleep that never reaps it.
    const parent = spawn("sh", ["-c", "true & echo $!; exec sleep 30"], { stdio: ["ignore", "pipe", "ignore"] });
    parent.stdout.setEncoding("utf8");
    const printed = await new Promise<string>((resolve) => parent.stdout.once("data", (chunk: string) => resolve(chunk)));
    const pid = Number(printed.trim());
    const deadline = Date.now() + 5_000;
    while (linuxStatFields(pid)?.[0] !== "Z" && Date.now() < deadline) { /* the child is exiting */ }
    expect(linuxStatFields(pid)?.[0]).toBe("Z");
    expect(pidAlive(pid)).toBe(false);
    parent.kill();
  });
```
Verify: packages/orch/src/backends/process.ts packages/orch/src/daemon/client/process.ts packages/orch/test/close-always.test.ts packages/orch/test/pid-liveness.test.ts packages/orch/scripts/parity/process-identity.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Go: util owns liveness
Run no command: no go, no vet, no test, no lint. Type the edits and report.
Create packages/orch-go/internal/util/linux-stat.go: package `util`, holding `LinuxStatFields` moved from `internal/processidentity/process-identity.go` with its doc comment and body unchanged, and the imports it needs (`os`, `path/filepath`, `strconv`, `strings`, and `internal/js`).
Create packages/orch-go/internal/util/pid-alive_unix.go:
```go
//go:build !windows

package util

import "syscall"

// PIDAlive reports whether the process exists and has not exited. A zombie has exited: it keeps its
// pid until its parent reaps it.
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	if err := syscall.Kill(pid, 0); err != nil {
		// EPERM means the process exists but belongs to another user.
		return err == syscall.EPERM
	}
	fields, ok := LinuxStatFields(pid)
	return !ok || len(fields) == 0 || fields[0] != "Z"
}
```
Create packages/orch-go/internal/util/pid-alive_windows.go:
```go
package util

import "syscall"

// processQueryLimitedInformation is the access right that reads a process's exit code.
const processQueryLimitedInformation = 0x1000

// stillActive is the exit code Windows reports for a process that has not exited.
const stillActive = 259

// PIDAlive reports whether the process exists and has not exited.
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	var code uint32
	return syscall.GetExitCodeProcess(handle, &code) == nil && code == stillActive
}
```
Edit packages/orch-go/internal/util/util.go:
- Delete the whole function `PIDAlive(pid any) bool` and its doc comment. Remove an import only when nothing else in util.go uses it.
Edit packages/orch-go/internal/processidentity:
- Delete the three files `process-identity_linux.go`, `process-identity_darwin.go`, `process-identity_windows.go` with plain `rm`. Each holds only `ProcessIsAlive`.
- In `process-identity.go`: delete `LinuxStatFields` and its doc comment; write `util.LinuxStatFields(` at each remaining call; write `IsAlive: util.PIDAlive` in `osProbe`; import `github.com/BryanCE/orch/packages/orch-go/internal/util`; remove an import only when nothing else in the file uses it.
- In `process-identity_test.go`: the case `"processIsAlive"` becomes `case "pidAlive":` with `parity.Same(t, call, util.PIDAlive(pid))`; each `IsAlive: ProcessIsAlive` becomes `IsAlive: util.PIDAlive`; import the util package.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>", "pending: <files>", or "blocked: <exact error>".

## T4 Go: callers use util.PIDAlive
Run no command: no go, no vet, no test, no lint. Type the edits and report.
`processidentity.ProcessIsAlive` no longer exists. `util.PIDAlive(pid int) bool` and `util.LinuxStatFields(pid int) ([]string, bool)` are in `packages/orch-go/internal/util`.
In each of these three files, replace every `processidentity.ProcessIsAlive(` with `util.PIDAlive(`, import `github.com/BryanCE/orch/packages/orch-go/internal/util` when the file does not, and remove the `processidentity` import only when nothing else in the file uses it:
- packages/orch-go/internal/backends/process.go (1 call)
- packages/orch-go/internal/daemon/client/process.go (8 calls)
- packages/orch-go/internal/daemon/server/doctor/context.go (1 call)
Create packages/orch-go/internal/util/pid-alive_linux_test.go:
```go
package util

import (
	"os/exec"
	"syscall"
	"testing"
	"unsafe"
)

// A child that has exited and has not been waited for is a zombie: it has a pid and is not alive.
func TestPIDAliveReadsAZombieAsDead(t *testing.T) {
	child := exec.Command("true")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	pid := child.Process.Pid
	t.Cleanup(func() { _ = child.Wait() })
	// waitid with WNOWAIT returns when the child has exited and leaves it a zombie.
	const pPid, wExited, wNoWait = 1, 4, 0x01000000
	var info [128]byte
	if _, _, errno := syscall.Syscall6(syscall.SYS_WAITID, pPid, uintptr(pid), uintptr(unsafe.Pointer(&info[0])), wExited|wNoWait, 0, 0); errno != 0 {
		t.Fatal(errno)
	}
	if PIDAlive(pid) {
		t.Fatalf("PIDAlive(%d) = true for a zombie", pid)
	}
}
```
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>", "pending: <files>", or "blocked: <exact error>".
