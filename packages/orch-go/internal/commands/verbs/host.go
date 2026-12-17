// `orch host`: the other machines orch runs agents on, and the SSH link orchd holds to each. `serve`
// is the far end of that link; orchd starts it over ssh and nobody types it.
package verbs

import (
	"context"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hostName is one settings key: no dots, nothing a shell or a table would mangle.
var hostName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var portNumber = regexp.MustCompile(`^[1-9][0-9]*$`)

// runningBuild is the orch this machine runs: its version and, for a build from a checkout, its commit.
type runningBuild struct {
	Version string
	Commit  orchd.Optional[string]
}

// HostCallTimeoutMs is how long a call that may bring a host's link up waits: ssh's own connect
// timeout, then the far side's answer.
func HostCallTimeoutMs(services types.DaemonClient) (int64, error) {
	current, err := services.Settings.Current()
	if err != nil {
		return 0, err
	}
	links := current.Links
	return links.ConnectTimeoutS*units.MSPerSecond + links.RequestTimeoutMS, nil
}

func lastSeenCell(view orchd.HostLinkView, now float64) string {
	if !view.LastSeen.Set {
		return "never"
	}
	return format.FormatAgeAt(view.LastSeen.Value, now) + " ago"
}

func commitCell(commit orchd.Optional[string]) string {
	return commit.Else("source").Value
}

// skewWarning says what to do when the far side's orch is not this one's. A release is its version:
// every install of one carries the commit its package was built from. Past the version, a build from a
// checkout is its commit. It is nil when they match, or when either runs from source.
func skewWarning(name string, greeting orchd.HostGreeting, local runningBuild) *string {
	if greeting.Version != local.Version {
		warning := fmt.Sprintf("warning: %s runs orch %s; this machine runs %s.", name, greeting.Version, local.Version)
		return &warning
	}
	remote := greeting.Commit
	if !remote.Set || !local.Commit.Set {
		return nil
	}
	if remote.Value != local.Commit.Value {
		warning := fmt.Sprintf("warning: %s runs orch built from %s; this machine runs %s.", name, remote.Value, local.Commit.Value)
		return &warning
	}
	return nil
}

// linkCell is the LINK cell: the link's state, a link waiting to redial said as what it is doing.
func linkCell(view orchd.HostLinkView) string {
	if string(view.State) == "backoff" {
		return "reconnecting"
	}
	return string(view.State)
}

// reasonCell is the REASON cell: why the link is not up and when the next dial is due, or, for a link
// that is up, that the far side runs another orch build.
func reasonCell(view orchd.HostLinkView, local runningBuild, now float64) string {
	if view.Greeting != nil {
		if warning := skewWarning(view.Name, *view.Greeting, local); warning != nil {
			return *warning
		}
		return ""
	}
	reason := ""
	if view.Reason.Set {
		reason = view.Reason.Value
	}
	if !view.RetryAt.Set {
		return reason
	}
	seconds := math.Max(0, math.Ceil((view.RetryAt.Value-now)/units.MSPerSecond))
	var attempt int64
	if view.Attempt.Set {
		attempt = view.Attempt.Value
	}
	return fmt.Sprintf("%s. Dial %d in %.0fs", reason, attempt+1, seconds)
}

// formatHostsTable is the table `orch hosts` prints: one row per configured host. now is the instant a
// wait until the next dial is counted from.
func formatHostsTable(hosts []orchd.HostLinkView, local runningBuild, now float64) string {
	rows := make([][]string, len(hosts))
	for i, view := range hosts {
		hostCell := "-"
		if view.Greeting != nil {
			hostCell = view.Greeting.Host.Name
		}
		rows[i] = []string{view.Name, view.Dest, linkCell(view), hostCell, lastSeenCell(view, now), reasonCell(view, local, now)}
	}
	return text.RenderTable([]string{"NAME", "DEST", "LINK", "HOST", "LAST SEEN", "REASON"}, rows, []int{16, 32, 14, 24, 12, 80})
}

// localBuild reads the version and commit of the orch running here.
func localBuild() (runningBuild, error) {
	manifest, err := util.PackageManifestAt()
	if err != nil {
		return runningBuild{}, err
	}
	return runningBuild{Version: manifest.Version, Commit: buildstamp.BuildCommit()}, nil
}

func listHosts(ctx context.Context, out *output.Output, services types.DaemonClient, json bool, clock func() time.Time) error {
	answer, err := commands.ReadRpc(ctx, out, services, wire.HostsCall(), nil)
	if err != nil {
		return err
	}
	if writeEmptyOrJson(out, answer.Hosts, json, "No hosts configured. Add one under hosts in settings.json.") {
		return nil
	}
	local, err := localBuild()
	if err != nil {
		return err
	}
	out.Print(formatHostsTable(answer.Hosts, local, types.Millis(clock())) + "\n")
	return nil
}

func checkHost(ctx context.Context, out *output.Output, services types.DaemonClient, name string, json bool) error {
	timeout, err := HostCallTimeoutMs(services)
	if err != nil {
		return err
	}
	view, err := commands.ReadRpc(ctx, out, services, wire.HostCheckCall(wire.HostCheckParams{Name: name}), &timeout)
	if err != nil {
		return err
	}
	if json {
		return commands.PrintJSON(out, view, true)
	}
	greeting := view.Greeting
	if greeting == nil {
		out.Print(fmt.Sprintf("%s: %s\n", view.Name, view.State))
		return nil
	}
	out.Print(fmt.Sprintf("%s: up. Host %s, %s, id %s. orch %s, built from %s.\n", view.Name, greeting.Host.Name, greeting.Host.Os, greeting.Host.Id, greeting.Version, commitCell(greeting.Commit)))
	local, err := localBuild()
	if err != nil {
		return err
	}
	if warning := skewWarning(view.Name, *greeting, local); warning != nil {
		out.Print(fmt.Sprintf("%s\n", *warning))
	}
	return nil
}

func forgetHost(ctx context.Context, out *output.Output, services types.DaemonClient, name string, json bool) error {
	result, err := commands.ReadRpc(ctx, out, services, wire.HostForgetCall(wire.HostForgetParams{Name: name}), nil)
	if err != nil {
		return err
	}
	if json {
		return commands.PrintJSON(out, result, false)
	}
	out.Print(fmt.Sprintf("Forgot which machine %s was. The next host to answer on its route takes the name.\n", name))
	return nil
}

// unknownShellRefusal names the shells a host may run.
func unknownShellRefusal(shell string) error {
	names := make([]string, len(orchd.HostShellValues))
	for i, known := range orchd.HostShellValues {
		names[i] = string(known)
	}
	return refusal.Die(fmt.Sprintf("--shell %s is not one of %s", shell, strings.Join(names, ", ")))
}

// hostFromFlags is the host as the flags state it, over what settings already hold for it: adding a
// host again keeps its destination, port, shell and orch_dir unless a flag changes them.
func hostFromFlags(invocation cli.Invocation, saved *types.HostSettings) (types.HostSettings, error) {
	dest, destGiven := invocation.Flags.Value("--dest")
	if !destGiven && saved != nil {
		dest, destGiven = saved.Dest, true
	}
	if !destGiven {
		return types.HostSettings{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	port, portGiven := invocation.Flags.Value("--port")
	shell, shellGiven := invocation.Flags.Value("--shell")
	if portGiven && !portNumber.MatchString(port) {
		return types.HostSettings{}, refusal.Die(fmt.Sprintf("--port %s is not a port number", port))
	}
	if shellGiven && !types.HostShell(shell).Valid() {
		return types.HostSettings{}, unknownShellRefusal(shell)
	}
	host := types.HostSettings{}
	if saved != nil {
		host = *saved
	}
	host.Dest = dest
	if portGiven {
		number, err := strconv.ParseFloat(port, 64)
		if err != nil {
			return types.HostSettings{}, err
		}
		value := int64(number)
		host.Port = orchd.Some(value)
	}
	if shellGiven {
		host.Shell = orchd.HostShell(shell)
	}
	return host, nil
}

// authorizeInstructions is the line to put in authorized_keys on a host, and where it goes.
func authorizeInstructions(name string, step wire.HostKeyResult) string {
	return strings.Join([]string{
		fmt.Sprintf("On %s, in %s, paste:", name, step.Where),
		"",
		"  " + step.Command,
		"",
		"Then, here:",
		"",
		"  orch host check " + name,
		"",
	}, "\n")
}

// presentedKeys is what a host presents, as orchd fetched it, or a refusal that says why no key came back.
func presentedKeys(ctx context.Context, out *output.Output, services types.DaemonClient, host types.HostSettings) (wire.HostScanResult, error) {
	timeout, err := HostCallTimeoutMs(services)
	if err != nil {
		return wire.HostScanResult{}, err
	}
	scan, err := commands.AskDaemon(ctx, out, services, wire.HostScanCall(wire.HostScanParams{Caller: identity.CallerCredential(services.Getenv), Host: host}), &timeout)
	if err != nil {
		return wire.HostScanResult{}, refusal.Die(fmt.Sprintf("could not fetch %s's host key: %s", host.Dest, err.Error()))
	}
	if len(scan.Keys) == 0 {
		return wire.HostScanResult{}, refusal.Die(host.Dest + " presented no host key")
	}
	return scan, nil
}

// installKey logs in once as the person and puts orch's key in place there. orchd runs the login in a
// terminal it holds; this one shows it and types into it, the password included. It returns what the
// host printed; nil when the login did not put the key in place.
func installKey(ctx context.Context, out *output.Output, services types.DaemonClient, host types.HostSettings) (printed *string, err error) {
	socket, err := commands.DialScreen(ctx, out, services)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := socket.Close(); err == nil {
			err = closeErr
		}
	}()
	id := util.RandomUUID()
	key := "host-login-" + id
	current, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	detach, err := cli.DetachByte(current.Attach.DetachKey)
	if err != nil {
		return nil, err
	}
	var output strings.Builder
	view := commands.ScreenView{Key: key, Replace: false}
	view.Open = func(send commands.ScreenSend, size commands.ScreenSize) {
		commands.SendCall(send, wire.HostAuthorizeCall(wire.HostAuthorizeParams{Caller: identity.CallerCredential(services.Getenv), Host: host, Key: key, Cols: int64(size.Cols), Rows: int64(size.Rows)}))
	}
	view.Opened = func(orchd.AttachScreenResult) {}
	view.Output = func(data string) { output.WriteString(data) }
	end, err := commands.ViewScreen(ctx, out, services, socket, detach, view)
	if err != nil {
		return nil, err
	}
	if end.Kind == "refused" {
		return nil, refusal.Die(end.Message)
	}
	if shared.AuthorizedIn(output.String()) {
		text := output.String()
		return &text, nil
	}
	return nil, nil
}

// askWindowsShell asks where orch runs on a Windows host. The person says; WSL first, the way orch is
// usually run there.
func askWindowsShell(ctx context.Context, name string, prompter setup.Prompter) (types.HostShell, error) {
	initial := "wsl"
	options := []setup.PromptOption{{Value: "wsl", Label: "Inside WSL"}, {Value: "windows", Label: "On Windows"}}
	answer, err := setup.PromptSelect(ctx, prompter, name+" runs Windows. Where is the orch you want it to run?", options, &initial)
	if err != nil {
		return "", err
	}
	if answer == nil {
		return "", refusal.Die(name + " was not added.")
	}
	return types.HostShell(*answer), nil
}

// placeOn is where on a host the orch is that its shell found, for the person reading.
func placeOn(name string, host types.HostSettings) string {
	if types.HostShell(host.Shell) == types.HostShellWsl {
		return "inside WSL on " + name
	}
	if types.HostShell(host.Shell) == types.HostShellWindows {
		return "on Windows on " + name
	}
	return "on " + name
}

// unusableOrch says why the orch a host reported cannot answer the link; nil when it can.
func unusableOrch(name string, host types.HostSettings, orch *string) *string {
	place := placeOn(name, host)
	if orch == nil {
		problem := fmt.Sprintf("orch's key is in place, but there is no orch %s. Install orch there, then run: orch host check %s", place, name)
		return &problem
	}
	// WSL sees the Windows PATH under /mnt; an orch there is Windows' install, not WSL's.
	if types.HostShell(host.Shell) == types.HostShellWsl && strings.HasPrefix(*orch, "/mnt/") {
		problem := fmt.Sprintf("orch's key is in place, but the only orch %s is %s, which is Windows' install. Install orch inside WSL there, then run: orch host check %s", place, *orch, name)
		return &problem
	}
	return nil
}

// addHost adds a host: confirm the key it presents, trust it, log in once to put orch's key in place,
// and check that the orch it will start answers. It is the human's alone, at a terminal: it decides
// which machines orch may reach.
func addHost(ctx context.Context, out *output.Output, reg *settings.Registry, services types.DaemonClient, invocation cli.Invocation, prompter setup.Prompter) error {
	if err := requireHostAdder(ctx, out, services); err != nil {
		return err
	}
	name, stated, err := statedHost(services, invocation)
	if err != nil {
		return err
	}
	scan, err := presentedKeys(ctx, out, services, stated)
	if err != nil {
		return err
	}
	if err := confirmKeys(out, name, stated, scan); err != nil {
		return err
	}
	shell, err := hostShell(ctx, name, stated, scan, prompter)
	if err != nil {
		return err
	}
	host := stated
	if shell != types.HostShellPosix {
		host.Shell = orchd.HostShell(shell)
	}
	if _, err := commands.ReadRpc(ctx, out, services, wire.HostTrustCall(wire.HostTrustParams{Caller: identity.CallerCredential(services.Getenv), Host: host, Keys: scan.Keys}), nil); err != nil {
		return err
	}
	if err := saveHost(ctx, out, reg, services, name, host); err != nil {
		return err
	}
	return installAndCheck(ctx, out, services, name, host)
}

// requireHostAdder refuses anyone but the human at a terminal.
func requireHostAdder(ctx context.Context, out *output.Output, services types.DaemonClient) error {
	self, err := commands.WhoAmI(ctx, out, services)
	if err != nil {
		return err
	}
	if self.Kind != "operator" {
		return refusal.Die("orch host add is the human's to run: it decides which machines orch may reach.")
	}
	if !util.IsTerminal(os.Stdin) {
		return refusal.Die("orch host add asks you to confirm the host's key; run it in a terminal.")
	}
	return nil
}

// statedHost is the host name and the settings the flags state for it, over what is saved.
func statedHost(services types.DaemonClient, invocation cli.Invocation) (string, types.HostSettings, error) {
	name, err := requiredWord(invocation, 0)
	if err != nil {
		return "", types.HostSettings{}, err
	}
	if !hostName.MatchString(name) {
		return "", types.HostSettings{}, refusal.Die(fmt.Sprintf("host name %s must be letters, digits, - and _", name))
	}
	current, err := services.Settings.Current()
	if err != nil {
		return "", types.HostSettings{}, err
	}
	var saved *types.HostSettings
	if known, present := current.Hosts[name]; present {
		saved = &known
	}
	stated, err := hostFromFlags(invocation, saved)
	return name, stated, err
}

// confirmKeys shows the keys the host presents and asks the human to trust them.
func confirmKeys(out *output.Output, name string, stated types.HostSettings, scan wire.HostScanResult) error {
	fingerprints := make([]string, len(scan.Keys))
	for i, key := range scan.Keys {
		fingerprints[i] = "  " + key.Fingerprint
	}
	out.Print(fmt.Sprintf("\n%s presents:\n\n%s\n\n", stated.Dest, strings.Join(fingerprints, "\n")))
	trusted, err := commands.ConfirmOn(out, os.Stdin, "Trust these keys for "+name+"?", false)
	if err != nil {
		return err
	}
	if !trusted {
		return refusal.Die(name + " was not added.")
	}
	return nil
}

// hostShell is the shell the flags name, else the one the human picks for a Windows host, else posix.
func hostShell(ctx context.Context, name string, stated types.HostSettings, scan wire.HostScanResult, prompter setup.Prompter) (types.HostShell, error) {
	if stated.Shell != "" {
		return types.HostShell(stated.Shell), nil
	}
	if scan.Windows {
		return askWindowsShell(ctx, name, prompter)
	}
	return types.HostShellPosix, nil
}

// saveHost records the host in the global settings.
func saveHost(ctx context.Context, out *output.Output, reg *settings.Registry, services types.DaemonClient, name string, host types.HostSettings) error {
	session, err := commands.OpenSettingsSession(ctx, out, reg, services, orchd.Optional[string]{}, nil)
	if err != nil {
		return refusal.Die(err.Error())
	}
	if err := session.Save(ctx, func() error { return settings.WriteSettingsValue(ctx, reg, session.Global, "hosts."+name, host) }); err != nil {
		return refusal.Die(err.Error())
	}
	return nil
}

// installAndCheck logs in once to install orch's key, or prints how to do it by hand, then checks
// the orch the link will run.
func installAndCheck(ctx context.Context, out *output.Output, services types.DaemonClient, name string, host types.HostSettings) error {
	out.Print(fmt.Sprintf("\nLogging in to %s once, as %s, to install orch's key. Type that account's password if ssh asks.\n\n", name, host.Dest))
	output, err := installKey(ctx, out, services, host)
	if err != nil {
		return err
	}
	if output == nil {
		step, err := commands.ReadRpc(ctx, out, services, wire.HostKeyCall(wire.HostKeyParams{Host: host}), nil)
		if err != nil {
			return err
		}
		out.Print(fmt.Sprintf("\nThat login did not install it. Do it by hand instead:\n\n%s", authorizeInstructions(name, step)))
		return nil
	}
	orch := shared.ReportedOrch(*output)
	if problem := unusableOrch(name, host, orch); problem != nil {
		return refusal.Die(*problem)
	}
	reported := ""
	if orch != nil {
		reported = *orch
	}
	out.Print(fmt.Sprintf("\nThe link will run %s %s.\n\nChecking the link...\n\n", reported, placeOn(name, host)))
	return checkHost(ctx, out, services, name, false)
}

// printHostKey prints the authorized_keys line for a configured host again.
func printHostKey(ctx context.Context, out *output.Output, services types.DaemonClient, name string) error {
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	host, present := current.Hosts[name]
	if !present {
		return refusal.Die(fmt.Sprintf("no host named %s in settings.hosts; add it with orch host add %s --dest user@host", name, name))
	}
	step, err := commands.ReadRpc(ctx, out, services, wire.HostKeyCall(wire.HostKeyParams{Host: host}), nil)
	if err != nil {
		return err
	}
	out.Print(authorizeInstructions(name, step))
	return nil
}

// pinnedOrigin is the origin `orch host serve` speaks for, which only the forced command can name.
func pinnedOrigin(invocation cli.Invocation) (orchd.HostId, error) {
	origin, given := invocation.Flags.Value("--origin")
	if !given || !types.IsHostIdText(origin) {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return orchd.HostId(origin), nil
}

// serveHost serves the link for the origin the forced command pins, over standard input and output.
func serveHost(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	origin, err := pinnedOrigin(invocation)
	if err != nil {
		return err
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	return client.ServeHostLink(ctx, os.Stdin, os.Stdout, client.ServeOptions{Timeouts: services.Settings, OrchDir: services.OrchDir, Origin: origin, Logger: services.Logger, ConnectTimeoutMs: current.Links.RequestTimeoutMS, Now: services.Now, Getenv: services.Getenv, Environ: services.Environ, Start: services.Start})
}

// CmdHost is `orch host`.
func CmdHost(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, args []string, prompter setup.Prompter) error {
	invocation, json, err := commands.ParseCommandJson("host", args)
	if err != nil {
		return err
	}
	daemon := commands.DaemonClientOf(services)
	switch invocation.Command.Name {
	case "add":
		return addHost(ctx, out, reg, daemon, invocation, prompter)
	case "key":
		name, err := commands.FirstPositional(invocation)
		if err != nil {
			return err
		}
		return printHostKey(ctx, out, daemon, name)
	case "check":
		name, err := commands.FirstPositional(invocation)
		if err != nil {
			return err
		}
		return checkHost(ctx, out, daemon, name, json)
	case "forget":
		name, err := commands.FirstPositional(invocation)
		if err != nil {
			return err
		}
		return forgetHost(ctx, out, daemon, name, json)
	case "serve":
		return serveHost(ctx, services, invocation)
	default:
		if len(invocation.Positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		return listHosts(ctx, out, daemon, json, services.Now)
	}
}
