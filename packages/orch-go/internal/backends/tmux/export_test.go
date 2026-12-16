package tmux

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"time"
)

var TmuxBackendOf = tmuxBackendOf

type TmuxBackend = tmuxBackend

var CallerTmuxPane = callerTmuxPane
var InsideTmux = insideTmux

var BestEffortTmux = bestEffortTmux
var ExecTmux = execTmux
var NoServerDetail = noServerDetail

type TmuxHandle = tmuxHandle

var WindowPaneRects = windowPaneRects

func (b *tmuxBackend) Runner() run.Runner { return b.runner }

func (b *tmuxBackend) Observe() func(types.ToolExecRecord) { return b.observe }

func (b *tmuxBackend) Now() func() time.Time { return b.now }
