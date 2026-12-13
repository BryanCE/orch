// `orch host`: the other machines orch runs agents on, and the SSH link orchd holds to each. `serve`
// is the far end of that link; orchd starts it over ssh and nobody types it.
package verbs

import (
	"context"
	"crypto/rand"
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
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hostName is one settings key: no dots, nothing a shell or a table would mangle.
var hostName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var portNumber = regexp.MustCompile(`^[1-9][0-9]*$`)

// LocalBuild is the orch this machine runs: its version and, for a build from a checkout, its commit.
type LocalBuild struct {
	Version string
	Commit  *string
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

func lastSeenCell(view orchd.HostLinkView) string {
	if view.LastSeen == nil {
		return "never"
	}
	return format.FormatAge(*view.LastSeen) + " ago"
}

func commitCell(commit *string) string {
	if commit == nil {
		return "source"
	}
	return *commit
}

// skewWarning says what to do when the far side's orch is not this one's. A release is its version:
// every install of one carries the commit its package was built from. Past the version, a build from a
// checkout is its commit. It is nil when they match, or when either runs from source.
func skewWarning(name string, greeting orchd.HostGreeting, local LocalBuild) *string {
	if greeting.Version != local.Version {
		warning := fmt.Sprintf("warning: %s runs orch %s; this machine runs %s.", name, greeting.Version, local.Version)
		return &warning
	}
	remote := greeting.Commit
	if remote == nil || local.Commit == nil {
		return nil
	}
	if *remote != *local.Commit {
		warning := fmt.Sprintf("warning: %s runs orch built from %s; this machine runs %s.", name, *remote, *local.Commit)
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
func reasonCell(view orchd.HostLinkView, local LocalBuild, now float64) string {
	if view.Greeting != nil {
		if warning := skewWarning(view.Name, *view.Greeting, local); warning != nil {
			return *warning
		}
		return ""
	}
	reason := ""
	if view.Reason != nil {
		reason = *view.Reason
	}
	if view.RetryAt == nil {
		return reason
	}
	seconds := math.Max(0, math.Ceil((*view.RetryAt-now)/units.MSPerSecond))
	var attempt int64
	if view.Attempt != nil {
		attempt = *view.Attempt
	}
	return fmt.Sprintf("%s. Dial %d in %.0fs", reason, attempt+1, seconds)
}

// FormatHostsTable is the table `orch hosts` prints: one row per configured host. now is the instant a
// wait until the next dial is counted from.
func FormatHostsTable(hosts []orchd.HostLinkView, local LocalBuild, now float64) string {
	rows := make([][]string, len(hosts))
	for i, view := range hosts {
		hostCell := "-"
		if view.Greeting != nil {
			hostCell = view.Greeting.Host.Name
		}
		rows[i] = []string{view.Name, view.Dest, linkCell(view), hostCell, lastSeenCell(view), reasonCell(view, local, now)}
	}
	return table.RenderTable([]string{"NAME", "DEST", "LINK", "HOST", "LAST SEEN", "REASON"}, rows, []int{16, 32, 14, 24, 12, 80})
}

// localBuild reads the version and commit of the orch running here.
func localBuild() (LocalBuild, error) {
	executable, err := os.Executable()
	if err != nil {
		return LocalBuild{}, err
	}
	root, err := util.PackageRoot(executable)
	if err != nil {
		return LocalBuild{}, err
	}
	manifest, err := util.PackageManifestAt(root)
	if err != nil {
		return LocalBuild{}, err
	}
	return LocalBuild{Version: manifest.Version, Commit: buildstamp.BuildCommit()}, nil
}

func listHosts(ctx context.Context, services types.DaemonClient, json bool) error {
	answer, err := commands.ReadRpc[wire.HostsResult](ctx, services, "hosts", nil, nil)
	if err != nil {
		return err
	}
	if WriteEmptyOrJson(answer.Hosts, json, "No hosts configured. Add one under hosts in settings.json.") {
		return nil
	}
	local, err := localBuild()
	if err != nil {
		return err
	}
	fmt.Print(FormatHostsTable(answer.Hosts, local, float64(time.Now().UnixMilli())) + "\n")
	return nil
}

func checkHost(ctx context.Context, services types.DaemonClient, name string, json bool) error {
	timeout, err := HostCallTimeoutMs(services)
	if err != nil {
		return err
	}
	view, err := commands.ReadRpc[wire.HostCheckResult](ctx, services, "host-check", map[string]any{"name": name}, &timeout)
	if err != nil {
		return err
	}
	if json {
		return commands.PrintJSON(view, true)
	}
	greeting := view.Greeting
	if greeting == nil {
		fmt.Printf("%s: %s\n", view.Name, view.State)
		return nil
	}
	fmt.Printf("%s: up. Host %s, %s, id %s. orch %s, built from %s.\n", view.Name, greeting.Host.Name, greeting.Host.Os, greeting.Host.Id, greeting.Version, commitCell(greeting.Commit))
	local, err := localBuild()
	if err != nil {
		return err
	}
	if warning := skewWarning(view.Name, *greeting, local); warning != nil {
		fmt.Printf("%s\n", *warning)
	}
	return nil
}

func forgetHost(ctx context.Context, services types.DaemonClient, name string, json bool) error {
	result, err := commands.ReadRpc[wire.HostForgetResult](ctx, services, "host-forget", map[string]any{"name": name}, nil)
	if err != nil {
		return err
	}
	if json {
		return commands.PrintJSON(result, false)
	}
	fmt.Printf("Forgot which machine %s was. The next host to answer on its route takes the name.\n", name)
	return nil
}

// hostFromFlags is the host as the flags state it, over what settings already hold for it: adding a
// host again keeps its destination, port, shell and orch_dir unless a flag changes them.
func hostFromFlags(invocation cli.Invocation, saved *types.HostSettings) (types.HostSettings, error) {
	dest := invocation.Flags.Value("--dest")
	if dest == nil && saved != nil {
		dest = &saved.Dest
	}
	if dest == nil {
		return types.HostSettings{}, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	port := invocation.Flags.Value("--port")
	shell := invocation.Flags.Value("--shell")
	if port != nil && !portNumber.MatchString(*port) {
		return types.HostSettings{}, commands.Die(fmt.Sprintf("--port %s is not a port number", *port))
	}
	if shell != nil && !types.HostShell(*shell).Valid() {
		names := make([]string, len(types.HostShells))
		for i, known := range types.HostShells {
			names[i] = string(known)
		}
		return types.HostSettings{}, commands.Die(fmt.Sprintf("--shell %s is not one of %s", *shell, strings.Join(names, ", ")))
	}
	host := types.HostSettings{}
	if saved != nil {
		host = *saved
	}
	host.Dest = *dest
	if port != nil {
		number, err := strconv.ParseFloat(*port, 64)
		if err != nil {
			return types.HostSettings{}, err
		}
		value := int64(number)
		host.Port = &value
	}
	if shell != nil {
		value := orchd.HostShell(*shell)
		host.Shell = &value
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
func presentedKeys(ctx context.Context, services types.DaemonClient, host types.HostSettings) (wire.HostScanResult, error) {
	timeout, err := HostCallTimeoutMs(services)
	if err != nil {
		return wire.HostScanResult{}, err
	}
	scan, err := commands.AskDaemon[wire.HostScanResult](ctx, services, "host-scan", map[string]any{"caller": identity.CallerCredential(os.Getenv), "host": host}, &timeout)
	if err != nil {
		return wire.HostScanResult{}, commands.Die(fmt.Sprintf("could not fetch %s's host key: %s", host.Dest, util.ErrorMessage(err)))
	}
	if len(scan.Keys) == 0 {
		return wire.HostScanResult{}, commands.Die(host.Dest + " presented no host key")
	}
	return scan, nil
}

// randomUUID is a version 4 UUID.
func randomUUID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}

// installKey logs in once as the person and puts orch's key in place there. orchd runs the login in a
// terminal it holds; this one shows it and types into it, the password included. It returns what the
// host printed; nil when the login did not put the key in place.
func installKey(ctx context.Context, services types.DaemonClient, host types.HostSettings) (*string, error) {
	socket, err := commands.DialScreen(ctx, services)
	if err != nil {
		return nil, err
	}
	defer socket.Close()
	id, err := randomUUID()
	if err != nil {
		return nil, err
	}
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
		send("host-authorize", map[string]any{"caller": identity.CallerCredential(os.Getenv), "host": host, "key": key, "cols": size.Cols, "rows": size.Rows})
	}
	view.Opened = func(orchd.AttachScreenResult) {}
	view.Output = func(data string) { output.WriteString(data) }
	end, err := commands.ViewScreenWith(ctx, services, socket, detach, view)
	if err != nil {
		return nil, err
	}
	if end.Kind == "refused" {
		return nil, commands.Die(end.Message)
	}
	if shared.AuthorizedIn(output.String()) {
		text := output.String()
		return &text, nil
	}
	return nil, nil
}

// askWindowsShell asks where orch runs on a Windows host. The person says; WSL first, the way orch is
// usually run there.
func askWindowsShell(name string) (types.HostShell, error) {
	initial := "wsl"
	options := []setup.PromptOption{{Value: "wsl", Label: "Inside WSL"}, {Value: "windows", Label: "On Windows"}}
	answer, err := setup.PromptSelect(setup.DefaultPrompter, name+" runs Windows. Where is the orch you want it to run?", options, &initial)
	if err != nil {
		return "", err
	}
	if answer == nil {
		return "", commands.Die(name + " was not added.")
	}
	return types.HostShell(*answer), nil
}

// placeOn is where on a host the orch is that its shell found, for the person reading.
func placeOn(name string, host types.HostSettings) string {
	if host.Shell != nil && types.HostShell(*host.Shell) == types.HostShellWsl {
		return "inside WSL on " + name
	}
	if host.Shell != nil && types.HostShell(*host.Shell) == types.HostShellWindows {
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
	if host.Shell != nil && types.HostShell(*host.Shell) == types.HostShellWsl && strings.HasPrefix(*orch, "/mnt/") {
		problem := fmt.Sprintf("orch's key is in place, but the only orch %s is %s, which is Windows' install. Install orch inside WSL there, then run: orch host check %s", place, *orch, name)
		return &problem
	}
	return nil
}

// addHost adds a host: confirm the key it presents, trust it, log in once to put orch's key in place,
// and check that the orch it will start answers. It is the human's alone, at a terminal: it decides
// which machines orch may reach.
func addHost(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	self, err := commands.WhoAmI(ctx, services)
	if err != nil {
		return err
	}
	if self.Kind != "operator" {
		return commands.Die("orch host add is the human's to run: it decides which machines orch may reach.")
	}
	if !commands.IsTerminal(os.Stdin) {
		return commands.Die("orch host add asks you to confirm the host's key; run it in a terminal.")
	}
	name, err := RequiredWord(invocation, 0)
	if err != nil {
		return err
	}
	if !hostName.MatchString(name) {
		return commands.Die(fmt.Sprintf("host name %s must be letters, digits, - and _", name))
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	var saved *types.HostSettings
	if known, present := current.Hosts[name]; present {
		saved = &known
	}
	stated, err := hostFromFlags(invocation, saved)
	if err != nil {
		return err
	}
	scan, err := presentedKeys(ctx, services, stated)
	if err != nil {
		return err
	}
	fingerprints := make([]string, len(scan.Keys))
	for i, key := range scan.Keys {
		fingerprints[i] = "  " + key.Fingerprint
	}
	fmt.Printf("\n%s presents:\n\n%s\n\n", stated.Dest, strings.Join(fingerprints, "\n"))
	trusted, err := setup.PromptConfirm(setup.DefaultPrompter, "Trust these keys for "+name+"?", false)
	if err != nil {
		return err
	}
	if trusted == nil || !*trusted {
		return commands.Die(name + " was not added.")
	}
	var shell types.HostShell
	if stated.Shell != nil {
		shell = types.HostShell(*stated.Shell)
	} else if scan.Windows {
		shell, err = askWindowsShell(name)
		if err != nil {
			return err
		}
	} else {
		shell = types.HostShellPosix
	}
	host := stated
	if shell != types.HostShellPosix {
		value := orchd.HostShell(shell)
		host.Shell = &value
	}
	if _, err := commands.ReadRpc[wire.HostTrustResult](ctx, services, "host-trust", map[string]any{"caller": identity.CallerCredential(os.Getenv), "host": host, "keys": scan.Keys}, nil); err != nil {
		return err
	}
	session, err := commands.OpenSettingsSession(ctx, services, nil, nil)
	if err != nil {
		return commands.Die(util.ErrorMessage(err))
	}
	if err := session.Save(ctx, func() error { return settings.WriteSettingsValue(ctx, session.Install, "hosts."+name, host) }); err != nil {
		return commands.Die(util.ErrorMessage(err))
	}
	fmt.Printf("\nLogging in to %s once, as %s, to install orch's key. Type that account's password if ssh asks.\n\n", name, host.Dest)
	output, err := installKey(ctx, services, host)
	if err != nil {
		return err
	}
	if output == nil {
		step, err := commands.ReadRpc[wire.HostKeyResult](ctx, services, "host-key", map[string]any{"host": host}, nil)
		if err != nil {
			return err
		}
		fmt.Printf("\nThat login did not install it. Do it by hand instead:\n\n%s", authorizeInstructions(name, step))
		return nil
	}
	orch := shared.ReportedOrch(*output)
	if problem := unusableOrch(name, host, orch); problem != nil {
		return commands.Die(*problem)
	}
	reported := ""
	if orch != nil {
		reported = *orch
	}
	fmt.Printf("\nThe link will run %s %s.\n\nChecking the link...\n\n", reported, placeOn(name, host))
	return checkHost(ctx, services, name, false)
}

// printHostKey prints the authorized_keys line for a configured host again.
func printHostKey(ctx context.Context, services types.DaemonClient, name string) error {
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	host, present := current.Hosts[name]
	if !present {
		return commands.Die(fmt.Sprintf("no host named %s in settings.hosts; add it with orch host add %s --dest user@host", name, name))
	}
	step, err := commands.ReadRpc[wire.HostKeyResult](ctx, services, "host-key", map[string]any{"host": host}, nil)
	if err != nil {
		return err
	}
	fmt.Print(authorizeInstructions(name, step))
	return nil
}

// pinnedOrigin is the origin `orch host serve` speaks for, which only the forced command can name.
func pinnedOrigin(invocation cli.Invocation) (types.HostId, error) {
	origin := invocation.Flags.Value("--origin")
	if origin == nil || !types.IsHostId(*origin) {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return types.HostId(*origin), nil
}

// CmdHost is `orch host`.
func CmdHost(ctx context.Context, services types.DaemonClient, args []string) error {
	invocation, err := commands.ParseCommand("host", args)
	if err != nil {
		return err
	}
	json := invocation.Flags.Has("--json")
	switch invocation.Command.Name {
	case "add":
		return addHost(ctx, services, invocation)
	case "key":
		name, err := RequiredWord(invocation, 0)
		if err != nil {
			return err
		}
		return printHostKey(ctx, services, name)
	case "check":
		name, err := RequiredWord(invocation, 0)
		if err != nil {
			return err
		}
		return checkHost(ctx, services, name, json)
	case "forget":
		name, err := RequiredWord(invocation, 0)
		if err != nil {
			return err
		}
		return forgetHost(ctx, services, name, json)
	case "serve":
		origin, err := pinnedOrigin(invocation)
		if err != nil {
			return err
		}
		current, err := services.Settings.Current()
		if err != nil {
			return err
		}
		return client.ServeHostLink(ctx, os.Stdin, os.Stdout, client.ServeOptions{OrchDir: services.OrchDir, Origin: origin, Logger: services.Logger, ConnectTimeoutMs: current.Links.RequestTimeoutMS})
	default:
		if len(invocation.Positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		return listHosts(ctx, services, json)
	}
}
