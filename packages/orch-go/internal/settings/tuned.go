package settings

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// tunedOf is the tuned settings a settings file holds, field by field.
func tunedOf(settings *types.OrchSettings) types.TunedSettings {
	var tuned types.TunedSettings
	tuned.Fleet.MaxAgentsPerPack = settings.Fleet.MaxAgentsPerPack
	tuned.Fleet.MaxAgentsPerTab = settings.Fleet.MaxAgentsPerTab
	tuned.Fleet.MaxDepth = settings.Fleet.MaxDepth
	tuned.Fleet.MinFreeMemoryMb = settings.Fleet.MinFreeMemoryMB
	tuned.Fleet.WorkerPeerTools = settings.Fleet.WorkerPeerTools
	tuned.Fleet.CrossSpace = settings.Fleet.CrossSpace
	tuned.Mail.ToSpawner = settings.Mail.ToSpawner
	tuned.Mail.ToWorker = settings.Mail.ToWorker
	tuned.Mail.ToOrch = settings.Mail.ToOrch
	tuned.Queue.MaxRetries = settings.Queue.MaxRetries
	tuned.Queue.DispatchConcurrency = settings.Queue.DispatchConcurrency
	if days := settings.Retention.EndedAgentsDays.Pointer(); days != nil {
		whole := int64(*days)
		tuned.Retention.EndedAgentsDays = orchd.Some(whole)
	}
	tuned.Retention.EndedAgentRowsMs = settings.Retention.EndedAgentRowsMS
	tuned.Retention.QueueDays = settings.Retention.QueueDays
	tuned.Retention.EventsDays = settings.Retention.EventsDays
	tuned.Retention.RunsDays = settings.Retention.RunsDays
	tuned.Retention.OutboxDays = settings.Retention.OutboxDays
	tuned.Retention.ControlOutcomesDays = settings.Retention.ControlOutcomesDays
	tuned.Retention.LogsDays = settings.Retention.LogsDays
	if interval := settings.Retention.SweepIntervalMS.Pointer(); interval != nil {
		tuned.Retention.SweepIntervalMs = *interval
	}
	tuned.Lock.Retries = settings.Lock.Retries
	tuned.Lock.IntervalMs = settings.Lock.IntervalMS
	tuned.Lock.StaleMs = settings.Lock.StaleMS
	tuned.Questions.RenagMs = settings.Questions.RenagMS
	tuned.Questions.RenagLimit = settings.Questions.RenagLimit
	tuned.Monitor.On = settings.Monitor.On
	tuned.Monitor.SummaryChars = settings.Monitor.SummaryChars
	tuned.MonitorTool.BatchMs = settings.MonitorTool.BatchMS
	tuned.MonitorTool.MaxEventsPerMinute = settings.MonitorTool.MaxEventsPerMinute
	tuned.MonitorTool.TailLines = settings.MonitorTool.TailLines
	tuned.Notification.Position = settings.Notification.Position
	tuned.Notification.TitleChars = settings.Notification.TitleChars
	tuned.LockedCommands.Commands = settings.LockedCommands.Commands
	tuned.LockedCommands.AppliesTo = settings.LockedCommands.AppliesTo
	tuned.DeniedCommands.Commands = settings.DeniedCommands.Commands
	tuned.DeniedCommands.AppliesTo = settings.DeniedCommands.AppliesTo
	tuned.GatedCommands = settings.GatedCommands
	tuned.SettingsFile.TypoMaxEdits = settings.SettingsFile.TypoMaxEdits
	tuned.Project.File = settings.Project.File
	tuned.Logging.Level = settings.Logging.Level
	tuned.Logging.SlowToolMs = settings.Logging.SlowToolMS
	tuned.Timeouts.WaitMs = settings.Timeouts.WaitMS
	tuned.Timeouts.AdapterCommandMs = settings.Timeouts.AdapterCommandMS
	tuned.Timeouts.NotifyMs = settings.Timeouts.NotifyMS
	tuned.Timeouts.SpawnAttachMs = settings.Timeouts.SpawnAttachMS
	tuned.Timeouts.SetupSmokeMs = settings.Timeouts.SetupSmokeMS
	tuned.Timeouts.SpawnAttachPollMs = settings.Timeouts.SpawnAttachPollMS
	tuned.Timeouts.LockWaitMs = settings.Timeouts.LockWaitMS
	tuned.Timeouts.ResetReadyMs = settings.Timeouts.ResetReadyMS
	tuned.Timeouts.ResetPollMs = settings.Timeouts.ResetPollMS
	tuned.Timeouts.DaemonProbeMs = settings.Timeouts.DaemonProbeMS
	tuned.Timeouts.AcpProbeMs = settings.Timeouts.ACPProbeMS
	tuned.Timeouts.ServerReadyMs = settings.Timeouts.ServerReadyMS
	tuned.Timeouts.SessionCloseMs = settings.Timeouts.SessionCloseMS
	tuned.Timeouts.ExitPollMs = settings.Timeouts.ExitPollMS
	tuned.Timeouts.CloseExitMs = settings.Timeouts.CloseExitMS
	tuned.Timeouts.AbortGapMs = settings.Timeouts.AbortGapMS
	tuned.Timeouts.MachineMs = settings.Timeouts.MachineMS
	tuned.Timeouts.DaemonConnectPollMs = settings.Timeouts.DaemonConnectPollMS
	tuned.Timeouts.DaemonStartAttemptMs = settings.Timeouts.DaemonStartAttemptMS
	tuned.Timeouts.DaemonProbeFloorMs = settings.Timeouts.DaemonProbeFloorMS
	tuned.Timeouts.DaemonBindGraceMs = settings.Timeouts.DaemonBindGraceMS
	tuned.Timeouts.DaemonStartGraceMs = settings.Timeouts.DaemonStartGraceMS
	tuned.Timeouts.DaemonWedgedExitMs = settings.Timeouts.DaemonWedgedExitMS
	tuned.Timeouts.DaemonStopExitMs = settings.Timeouts.DaemonStopExitMS
	tuned.Servers.IdleMs = settings.Servers.IdleMS
	tuned.Servers.SilenceMs = settings.Servers.SilenceMS
	tuned.Servers.ReconnectMs = settings.Servers.ReconnectMS
	tuned.Servers.BackfillMessages = settings.Servers.BackfillMessages
	tuned.Defaults.Worktree = settings.Defaults.Worktree
	tuned.Defaults.Thinking = settings.Defaults.Thinking
	tuned.Defaults.ThinkingByHarness = stringKeys(settings.Defaults.ThinkingByHarness)
	tuned.Defaults.Forms = stringKeys(settings.Defaults.Forms)
	tuned.Defaults.Extensions = stringKeys(settings.Defaults.Extensions)
	tuned.Daemon.TcpPort = settings.Daemon.TCPPort
	tuned.Daemon.WorkTickMs = settings.Daemon.WorkTickMS
	tuned.Daemon.LivenessPollMs = settings.Daemon.LivenessPollMS
	tuned.Daemon.BridgeReconnectMs = settings.Daemon.BridgeReconnectMS
	tuned.Daemon.OutboxMaxAttempts = settings.Daemon.OutboxMaxAttempts
	tuned.Daemon.ReportTimeoutMs = settings.Daemon.ReportTimeoutMS
	tuned.Daemon.RequestTimeoutMs = settings.Daemon.RequestTimeoutMS
	tuned.Daemon.ReconnectBaseMs = settings.Daemon.ReconnectBaseMS
	tuned.Daemon.ReconnectCapMs = settings.Daemon.ReconnectCapMS
	tuned.Daemon.SubscriberQueueBytes = settings.Daemon.SubscriberQueueBytes
	tuned.Daemon.HarnessEventBatchMs = settings.Daemon.HarnessEventBatchMS
	tuned.Daemon.HarnessEventChars = settings.Daemon.HarnessEventChars
	tuned.Daemon.ReportTextChars = settings.Daemon.ReportTextChars
	tuned.Doctor.UnclaimedAfterMs = settings.Doctor.UnclaimedAfterMS
	tuned.Grants.KeyName = settings.Grants.KeyName
	tuned.Grants.ChallengeTtlMs = settings.Grants.ChallengeTTLMS
	tuned.Grants.CallTimeoutMs = settings.Grants.CallTimeoutMS
	tuned.Grants.ApprovalTtlMs = settings.Grants.ApprovalTTLMS
	tuned.Update.Check = settings.Update.Check
	tuned.Update.Channel = settings.Update.Channel
	tuned.Update.RegistryUrl = settings.Update.RegistryURL
	tuned.Update.FetchTimeoutMs = settings.Update.FetchTimeoutMS
	tuned.Update.InstallCommand = settings.Update.InstallCommand
	tuned.Update.InstallTimeoutMs = settings.Update.InstallTimeoutMS
	tuned.Pty.ScrollbackLines = settings.Pty.ScrollbackLines
	tuned.Pty.Cols = settings.Pty.Cols
	tuned.Pty.Rows = settings.Pty.Rows
	tuned.Pty.Term = settings.Pty.Term
	tuned.Attach.QueueBytes = settings.Attach.QueueBytes
	tuned.Attach.DetachKey = settings.Attach.DetachKey
	tuned.Links.SshCommand = settings.Links.SSHCommand
	tuned.Links.SshKeygenCommand = settings.Links.SSHKeygenCommand
	tuned.Links.SshKeyscanCommand = settings.Links.SSHKeyscanCommand
	tuned.Links.ConnectTimeoutS = settings.Links.ConnectTimeoutS
	tuned.Links.KeepaliveIntervalS = settings.Links.KeepaliveIntervalS
	tuned.Links.KeepaliveCount = settings.Links.KeepaliveCount
	tuned.Links.RequestTimeoutMs = settings.Links.RequestTimeoutMS
	tuned.Links.DeliverTimeoutMs = settings.Links.DeliverTimeoutMS
	tuned.Links.ReceiptTtlMs = settings.Links.ReceiptTTLMS
	tuned.Links.PingIntervalMs = settings.Links.PingIntervalMS
	tuned.Links.SilenceTimeoutMs = settings.Links.SilenceTimeoutMS
	tuned.Links.RetryAfterLossMs = settings.Links.RetryAfterLossMS
	tuned.Links.RetryResetAfterMs = settings.Links.RetryResetAfterMS
	tuned.Links.RetryFloorMs = settings.Links.RetryFloorMS
	tuned.Links.RetryCapMs = settings.Links.RetryCapMS
	tuned.Links.ResumeMaxAgeMs = settings.Links.ResumeMaxAgeMS
	tuned.Workers.InheritMcp = settings.Workers.InheritMCP
	tuned.Workers.InheritSkills = settings.Workers.InheritSkills
	tuned.Workers.BuiltinTools = settings.Workers.BuiltinTools
	tuned.Workers.CompactAtTokens = wholeTokens(settings.Workers.CompactAtTokens)
	tuned.Orchs.AppendSystemPrompt = settings.Orchs.AppendSystemPrompt
	tuned.Agents.Env = settings.Agents.Env
	tuned.Agents.WritableSettings = settings.Agents.WritableSettings
	tuned.Tiling.FirstSplit = settings.Tiling.FirstSplit
	tuned.Worktrees.Provider = settings.Worktrees.Provider
	tuned.Worktrees.BranchPrefix = settings.Worktrees.BranchPrefix
	tuned.Worktrees.Directory = settings.Worktrees.Directory
	tuned.Worktrees.WorktrunkCommands = settings.Worktrees.WorktrunkCommands
	tuned.Worktrees.CopyIgnored = settings.Worktrees.CopyIgnored
	tuned.Worktrees.TimeoutMs = settings.Worktrees.TimeoutMs
	tuned.Counts.Tail = settings.Counts.Tail
	tuned.Counts.Peek = settings.Counts.Peek
	tuned.Council.Directory = settings.Council.Directory
	tuned.Council.Scale = settings.Council.Scale
	tuned.Council.Stop = settings.Council.Stop
	tuned.Council.Rounds = settings.Council.Rounds
	tuned.Council.TargetScore = settings.Council.TargetScore
	tuned.Council.Patience = settings.Council.Patience
	tuned.Council.Context = settings.Council.Context
	tuned.Council.Models = stringKeys(settings.Council.Models)
	tuned.Skills.Install = settings.Skills.Install
	tuned.Skills.Store = settings.Skills.Store
	tuned.Skills.Link = settings.Skills.Link
	return tuned
}

// stringKeys is a map keyed by plain strings, nil when the map is nil.
func stringKeys[K ~string, V any](entries map[K]V) map[string]V {
	if entries == nil {
		return nil
	}
	keyed := make(map[string]V, len(entries))
	for key, entry := range entries {
		keyed[string(key)] = entry
	}
	return keyed
}

// wholeTokens is a compaction table with each point cut to whole tokens.
func wholeTokens(table types.CompactionTable) map[string]map[string]int64 {
	if table == nil {
		return nil
	}
	whole := make(map[string]map[string]int64, len(table))
	for harness, points := range table {
		if points == nil {
			whole[harness] = nil
			continue
		}
		whole[harness] = make(map[string]int64, len(points))
		for model, point := range points {
			whole[harness][model] = int64(point)
		}
	}
	return whole
}
