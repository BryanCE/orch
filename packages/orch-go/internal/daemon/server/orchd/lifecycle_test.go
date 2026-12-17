package orchd_test

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine/machinetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	proto "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/testenv"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// freePort is a TCP port nothing listens on, so a test orchd never meets the one on this machine.
func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := listener.Close(); err != nil {
			t.Error(err)
		}
	}()
	var addr *net.TCPAddr
	switch held := listener.Addr().(type) {
	case *net.TCPAddr:
		addr = held
	default:
		t.Fatalf("listener address %v is not TCP", listener.Addr())
	}
	return addr.Port
}

// bootOrchd starts orchd in this process on an orch dir of its own and stops it when the test ends.
func bootOrchd(t *testing.T) (context.Context, types.OrchDir) {
	t.Helper()
	dir := t.TempDir()
	text := fmt.Sprintf(`{
  "schemaVersion": %d,
  "runtime": "node",
  "enabled": { "adapters": ["pi"], "backends": ["headless"] },
  "defaults": { "adapter": "pi", "backend": "headless" },
  "fleet": { "min_free_memory_mb": 1 },
  "daemon": { "tcp_port": %d }
}
`, settings.SETTINGS_SCHEMA, freePort(t))
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	// A harness adapter writes into the user's home (pi's extension link, its trust file): the test has its own.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ORCH_DIR", dir)
	t.Setenv("ORCH_DAEMON_DISCOVERY_DIR", t.TempDir())
	t.Setenv("ORCHD_ENTRYPOINT", os.Args[0])
	// The test binary is no install: orchd answers as the checkout's own orch, so its package root is packages/orch.
	checkout, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "orch", "bin", "orch.ts"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(util.RunAs(checkout))
	// A test binary carries no build stamp; the CLI reads its package name and version from one.
	name, version := buildstamp.PackageName, buildstamp.PackageVersion
	buildstamp.PackageName, buildstamp.PackageVersion = "@bryance/orch", "0.0.0"
	t.Cleanup(func() { buildstamp.PackageName, buildstamp.PackageVersion = name, version })
	stay := func(int) {}
	ctx := context.Background()
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state, err := orchd.StartDaemon(ctx, machinetest.OS(t), reg, false, stay)
	if err != nil {
		t.Fatal(err)
	}
	if state.Server == nil {
		t.Fatal("orchd refused to start on a new orch dir")
	}
	t.Cleanup(func() { orchd.ShutDown(ctx, state, "test", stay) })
	t.Cleanup(func() { logFailure(t, dir) })
	return ctx, types.OrchDir(dir)
}

// logFailure prints what orchd and its agents logged, when the test failed.
func logFailure(t *testing.T, dir string) {
	if !t.Failed() {
		return
	}
	logs, _ := filepath.Glob(filepath.Join(dir, "logs", "*"))
	top, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	for _, file := range append(top, logs...) {
		text, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		t.Logf("%s:\n%s", file, text)
	}
}

func TestOrchdBootsAndAnswers(t *testing.T) {
	ctx, dir := bootOrchd(t)
	status, err := commands.FetchDaemonStatus(ctx, dir, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if status.Held != 0 {
		t.Fatalf("a new orchd holds %d agents", status.Held)
	}
}

// orch runs one command line in this process, as the CLI does, and returns what it printed and its exit code.
func orch(ctx context.Context, t *testing.T, args ...string) (string, int) {
	cwd, _ := os.Getwd()
	var printed strings.Builder
	code := index.CommandLine{Machine: machinetest.OS(t), Cwd: cwd, Files: assets.Files, Stdout: output.New(&printed)}.Run(ctx, args)
	return printed.String(), code
}

// fakeHarnessEnv names the harness this test binary stands in for when the fake on PATH runs it.
const fakeHarnessEnv = "ORCH_TEST_FAKE_HARNESS"

// fakeModelEnv names the file the fake harness reads its model's answer from. A run stays working until the file exists.
const fakeModelEnv = "ORCH_TEST_FAKE_MODEL"

// TestMain runs the tests, or the fake harness when the fake on PATH started this binary.
func TestMain(m *testing.M) {
	if os.Getenv(fakeHarnessEnv) == "pi" {
		if err := recordFakeProcess(os.Getenv(fakeModelEnv)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(fakePi(os.Args[1:]))
	}
	// The suite stands in for a human at a terminal: the session that runs it is no caller of its orchd.
	kept := testenv.Isolated(os.Environ())
	os.Clearenv()
	for _, entry := range kept {
		name, value, _ := strings.Cut(entry, "=")
		_ = os.Setenv(name, value)
	}
	os.Exit(m.Run())
}

// fakeModel is the model behind the fake harness: a run of the harness stays working until the test answers it.
type fakeModel struct{ file string }

// answer ends the run the fake harness is working on, and every later one, with reply.
func (m fakeModel) answer(t *testing.T, reply string) {
	t.Helper()
	draft := m.file + ".draft"
	if err := os.WriteFile(draft, []byte(reply), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(draft, m.file); err != nil {
		t.Fatal(err)
	}
}

// release lets the fake harness exit once its run is done. A real harness keeps its session until the orch lets
// it go, so its process is alive while the agent reads done.
func (m fakeModel) release(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(holdFile(m.file), nil, 0o600); err != nil {
		t.Error(err)
	}
}

// holdFile is the file that releases a fake harness held after its run is done.
func holdFile(answer string) string { return answer + ".release" }

// fakeHarness puts a program named name first on PATH. It is this test binary, which answers as the harness does.
// The program is a hard link to the binary under the harness's name, keeping the binary's extension: Windows finds
// a program on PATH only by its extension, and a shell script is no program there.
func fakeHarness(t *testing.T, name string) fakeModel {
	t.Helper()
	bin := t.TempDir()
	link := filepath.Join(bin, name+filepath.Ext(os.Args[0]))
	if err := os.Link(os.Args[0], link); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeHarnessEnv, name)
	model := fakeModel{file: filepath.Join(t.TempDir(), "answer")}
	t.Setenv(fakeModelEnv, model.file)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Registered last, so it runs before the bin directory goes and after the daemon stops.
	t.Cleanup(func() {
		model.release(t)
		awaitFakesExited(t, model.file)
		if err := os.Remove(link); err != nil {
			t.Error(err)
		}
	})
	return model
}

// fakeProcesses is the folder where each fake harness process records its id, beside the model's answer file.
func fakeProcesses(answer string) string { return answer + ".pids" }

// recordFakeProcess records this fake harness process's id, so the test can wait for it to exit.
func recordFakeProcess(answer string) error {
	folder := fakeProcesses(answer)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, strconv.Itoa(os.Getpid())), nil, 0o600)
}

// awaitFakesExited waits until no fake harness process runs. Windows holds open every file a running process
// has open, and lets a hard link to its program go while it runs, so only its exit frees the test's folders.
func awaitFakesExited(t *testing.T, answer string) {
	t.Helper()
	entries, err := os.ReadDir(fakeProcesses(answer))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if !slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return fakeRuns(entry.Name()) }) {
			return
		}
	}
	t.Errorf("a fake harness process still runs after its release")
}

// fakeRuns reports whether the fake harness process with the recorded id still runs.
func fakeRuns(recorded string) bool {
	pid, err := strconv.Atoi(recorded)
	return err == nil && util.PIDAlive(pid)
}

// fakeModelAnswer waits for the test to answer the run, and returns the answer.
func fakeModelAnswer() (string, error) {
	file := os.Getenv(fakeModelEnv)
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		reply, err := os.ReadFile(file)
		if err == nil {
			return string(reply), nil
		}
	}
	return "", fmt.Errorf("the test never answered the run: no %s", file)
}

// fakeHoldSession keeps the fake harness alive after its run is done, until the test releases it.
func fakeHoldSession() error {
	file := holdFile(os.Getenv(fakeModelEnv))
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(file); err == nil {
			return nil
		}
	}
	return fmt.Errorf("the test never released the session: no %s", file)
}

// fakePiModels is the table `pi --list-models` prints: one model, fake/model.
const fakePiModels = `provider  model  context  max-out  thinking  images
fake      model  200K     64K      yes       yes
`

// fakePi answers what orch asks of pi: its version, its model table, and a headless run of one prompt.
func fakePi(args []string) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("0.70.2")
		return 0
	}
	if len(args) == 1 && args[0] == "--list-models" {
		fmt.Print(fakePiModels)
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "fake pi runs one prompt and has none")
		return 1
	}
	reg, err := settings.LoadRegistry()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake pi:", err)
		return 1
	}
	if err := fakePiRun(reg, args[len(args)-1]); err != nil {
		fmt.Fprintln(os.Stderr, "fake pi:", err)
		return 1
	}
	return 0
}

// fakePiRun does over the daemon socket what orch's bridge does inside pi for one headless run: it identifies
// the session, attaches, reports the run working, and when the model answers reports the result and done.
func fakePiRun(reg *settings.Registry, prompt string) error {
	ctx := context.Background()
	composed, err := services.CreateServices(reg, machine.Facts{Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname})
	if err != nil {
		return err
	}
	link := agent.CreateDaemonLink(composed.OrchDir, composed.Settings, logtest.Discard{})
	session := fmt.Sprintf("fake-session-%d", os.Getpid())
	key, err := link.Identify(ctx, "pi", proto.Some(session))
	if err != nil {
		return err
	}
	if !key.Set {
		return fmt.Errorf("orchd gave the session no key")
	}
	link.Attach(context.Background(), key.Value, func(proto.BridgeDelivery) {}, nil)
	defer link.Detach()
	for deadline := time.Now().Add(20 * time.Second); !link.Attached(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			return fmt.Errorf("the link to orchd never attached")
		}
	}
	model := proto.ModelRef{Provider: "fake", Id: "model"}
	tokens := proto.ReportedTokens{Input: 3, Output: 1}
	sessionPath := filepath.Join(os.TempDir(), session+".jsonl")
	started := float64(time.Now().UnixMilli())
	working := proto.AgentStateWorking
	if _, err := link.ReportStatus(ctx, key.Value, proto.StatusPatch{
		State: working, Model: proto.PatchSet(model), Task: proto.PatchSet(prompt), SessionId: proto.PatchSet(session),
		StartedAt: proto.PatchSet(started), FinishedAt: proto.PatchReset[float64](),
		SessionPath: proto.PatchSet(sessionPath),
	}); err != nil {
		return err
	}
	reply, err := fakeModelAnswer()
	if err != nil {
		return err
	}
	if err := os.WriteFile(sessionPath, []byte(fakePiSession(prompt, reply)), 0o644); err != nil {
		return err
	}
	finished := float64(time.Now().UnixMilli())
	if _, err := link.ReportResult(ctx, key.Value, proto.ResultReport{
		Text: reply, Task: proto.PatchSet(prompt), Model: proto.PatchSet(model), Tokens: proto.PatchSet(tokens),
		Cost: proto.PatchSet(0.0), Turns: proto.PatchSet(1.0), FinishedAt: finished,
	}); err != nil {
		return err
	}
	done := proto.AgentStateDone
	if _, err := link.ReportStatus(ctx, key.Value, proto.StatusPatch{
		State: done, LastText: proto.PatchSet(reply), Tokens: proto.PatchSet(tokens), Turns: proto.PatchSet(1.0),
		FinishedAt: proto.PatchSet(finished),
	}); err != nil {
		return err
	}
	fmt.Println(reply)
	return fakeHoldSession()
}

// fakePiSession is the file pi writes for one turn, each message stamped with a millisecond number as pi does: the model chosen, the prompt, and the answer with its usage.
func fakePiSession(prompt, reply string) string {
	return strings.Join([]string{
		`{"type":"model_change","timestamp":"2026-07-20T10:00:00Z","provider":"fake","modelId":"model"}`,
		fmt.Sprintf(`{"type":"message","timestamp":"2026-07-20T10:00:01Z","message":{"role":"user","timestamp":1784541601000,"content":[{"type":"text","text":%q}]}}`, prompt),
		fmt.Sprintf(`{"type":"message","timestamp":"2026-07-20T10:00:02Z","message":{"role":"assistant","timestamp":1784541602000,"model":"model","provider":"fake","content":[{"type":"text","text":%q}],"usage":{"input":3,"output":1}}}`, reply),
	}, "\n") + "\n"
}

func TestOrchdAnswersTheReadVerbs(t *testing.T) {
	ctx, _ := bootOrchd(t)
	for _, verb := range [][]string{{"status"}, {"status", "--json"}, {"status", "--capacity"}, {"whoami"}, {"runs"}, {"questions"}, {"orchs"}, {"host"}, {"queue", "list"}, {"logs"}, {"daemon", "status"}} {
		t.Run(strings.Join(verb, " "), func(t *testing.T) {
			printed, code := orch(ctx, t, verb...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, printed)
			}
		})
	}
}

// runOrch runs one orch command line and fails the test when it exits non-zero. It returns what the command printed.
func runOrch(ctx context.Context, t *testing.T, args ...string) string {
	t.Helper()
	printed, code := orch(ctx, t, args...)
	t.Logf("orch %s -> exit %d\n%s", strings.Join(args, " "), code, printed)
	if code != 0 {
		t.Fatalf("orch %s failed", strings.Join(args, " "))
	}
	return printed
}

func TestOrchdRunsAHeadlessAgent(t *testing.T) {
	model := fakeHarness(t, "pi")
	ctx, _ := bootOrchd(t)
	runOrch(ctx, t, "spawn", "probe", "--plexer", "headless", "--harness", "pi", "--model", "fake/model", "--prompt", "say ready")
	model.answer(t, "ready")
	runOrch(ctx, t, "wait", "probe")
	if result := runOrch(ctx, t, "result", "probe"); !strings.Contains(result, "ready") {
		t.Fatalf("result does not hold the agent's answer: %s", result)
	}
	runOrch(ctx, t, "status", "--json")
	if tail := runOrch(ctx, t, "tail", "probe"); !strings.Contains(tail, "turns: 1") || strings.Contains(tail, "(no entries)") {
		t.Fatalf("tail does not show the turn: %s", tail)
	}
	runOrch(ctx, t, "close", "probe")
}
