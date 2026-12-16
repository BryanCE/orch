package link

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

var SSHSpawner = sshSpawner

type LinkProcess = linkProcess
type LinkUnanswered = linkUnanswered

func (l *HostLinks) SetSpawn(spawn linkSpawner) {
	l.spawn = spawn
}

func (l *HostLink) Alive(ctx context.Context, processes []orchd.HostedProcess) ([]bool, error) {
	return l.alive(ctx, processes)
}
