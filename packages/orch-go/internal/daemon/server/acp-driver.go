package server

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// acpDriver is the HeldSessionDriver of an ACP binding.
type acpDriver struct {
	role  types.AcpRole
	hooks acpProbeHooks
}

// AcpDriver builds the held-session driver for a harness that speaks ACP over stdio.
func AcpDriver(role types.AcpRole) types.HeldSessionDriver {
	return newAcpDriver(role)
}

// newAcpDriver is the ACP driver of role. Its hooks read the facts of the running process.
func newAcpDriver(role types.AcpRole) acpDriver {
	return acpDriver{role: role, hooks: acpProbeHooks{environ: os.Environ, getwd: os.Getwd, manifest: util.PackageManifestAt}}
}

// SharesSessions is whether one process serves every agent's session.
func (d acpDriver) SharesSessions() bool { return d.role.SharesSessions() }

// Terminal is nil: an ACP binding has no terminal program to attach.
func (d acpDriver) Terminal() types.TerminalAttachRole { return nil }

// Connect starts the agent process and returns the connection its session opens on.
func (d acpDriver) Connect(_ context.Context, opts types.BackendSpawnOpts, env map[string]string, context types.SessionOpenContext) (types.SessionConnection, error) {
	cwd := ""
	if opts.Cwd != nil {
		cwd = *opts.Cwd
	} else {
		dir, err := d.hooks.getwd()
		if err != nil {
			return nil, err
		}
		cwd = dir
	}
	merged := environMap(d.hooks.environ())
	for key, value := range env {
		value := value
		merged[key] = &value
	}
	for key, value := range d.role.Env(opts.SpawnOpts()) {
		value := value
		merged[key] = &value
	}
	child := context.Pipes.Spawn(types.PipesSpawn{Argv: d.role.Argv(opts.SpawnOpts()), Cwd: cwd, Env: util.DefinedEnv(merged)})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		if child.Exited != nil {
			<-child.Exited
		}
	}()
	var release sync.Once
	return &acpConnection{
		child:    child,
		exited:   exited,
		opts:     opts,
		context:  context,
		manifest: d.hooks.manifest,
		release: func() {
			release.Do(func() {
				if err := child.Kill(); err != nil {
					context.Logger.Warn("acp.child-kill-failed", orchlog.Text("error", err.Error()))
				}
			})
		},
	}, nil
}

// acpConnection is an agent process ready for one session.
type acpConnection struct {
	child    types.PipesProcess
	exited   <-chan struct{}
	opts     types.BackendSpawnOpts
	context  types.SessionOpenContext
	manifest func() (util.PackageManifest, error)
	release  func()
}

// Process describes the process the session runs in.
func (c *acpConnection) Process() types.SessionProcess {
	return types.SessionProcess{Pid: c.child.PID, Exited: c.exited, Shared: false, OnStderr: c.child.OnStderr, Release: c.release}
}

// acpOpenOf turns a session-open request into the ACP open it asks for.
func acpOpenOf(open types.SessionOpen) (acp.AcpOpen, error) {
	switch o := open.(type) {
	case types.SessionOpenNew:
		return acp.AcpOpenNew{Cwd: o.Cwd}, nil
	case types.SessionOpenExisting:
		return acp.AcpOpenExisting{Cwd: o.Cwd, SessionId: o.SessionId}, nil
	}
	return nil, fmt.Errorf("unknown session open %T", open)
}

// Open opens the session on the process, then selects the model and thinking level the spawn asked for.
func (c *acpConnection) Open(ctx context.Context, open types.SessionOpen, events types.SessionLinkEvents) (types.HeldSession, error) {
	acpOpen, err := acpOpenOf(open)
	if err != nil {
		return types.HeldSession{}, err
	}
	info, err := c.manifest()
	if err != nil {
		return types.HeldSession{}, err
	}
	link, err := acp.OpenAcpLink(ctx, acp.AcpStreams{Input: c.child.Input, Output: c.child.Output}, acpOpen, acp.AcpClientInfo{Name: info.Name, Version: info.Version}, events)
	if err != nil {
		return types.HeldSession{}, err
	}
	if err := c.selectSpawnChoices(ctx, link); err != nil {
		link.Link.Close()
		return types.HeldSession{}, err
	}
	return types.HeldSession{
		Link:      link.Link,
		SessionId: link.Session.SessionID(),
		Close: func(ctx context.Context) error {
			link.Link.Close()
			select {
			case <-link.Session.Ended():
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}, nil
}

// selectSpawnChoices selects the model, then the thinking level, the spawn asked for. A level the
// agent does not offer is logged and skipped.
func (c *acpConnection) selectSpawnChoices(ctx context.Context, link acp.AcpLink) error {
	if c.opts.Model != nil {
		if err := link.Session.SetModel(ctx, *c.opts.Model); err != nil {
			return err
		}
	}
	if c.opts.Thinking == nil {
		return nil
	}
	applied, err := link.Session.SetThinking(ctx, string(*c.opts.Thinking))
	if err != nil {
		return err
	}
	if !applied && c.context.Logger != nil {
		c.context.Logger.Warn("acp.thinking-not-offered", orchlog.Text("thinking", string(*c.opts.Thinking)))
	}
	return nil
}

// Reopens is whether the agent can reopen a recorded session: it offers load or resume. An agent
// that cannot be probed does not.
func (d acpDriver) Reopens(ctx context.Context, pipes types.PipesProvider, settings types.OrchSettings) (bool, error) {
	offered, err := probeBinding(ctx, pipes, d.role, settings.Timeouts.ACPProbeMS, d.hooks)
	if err != nil {
		return false, nil
	}
	return offered.Load || offered.Resume, nil
}

// Probe asks the agent who it is.
func (d acpDriver) Probe(ctx context.Context, context types.SessionOpenContext) (types.DriverIdentity, error) {
	answer, err := probeBinding(ctx, context.Pipes, d.role, context.Settings().Timeouts.ACPProbeMS, d.hooks)
	if err != nil {
		return types.DriverIdentity{}, err
	}
	name := strings.Join(d.role.Argv(types.SpawnOpts{}), " ")
	if answer.Name != nil {
		name = *answer.Name
	}
	version := fmt.Sprintf("ACP protocol %d", answer.ProtocolVersion)
	if answer.Version != nil {
		version = *answer.Version
	}
	return types.DriverIdentity{Name: name, Version: version}, nil
}
