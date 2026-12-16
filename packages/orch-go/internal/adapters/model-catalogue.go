package adapters

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const catalogueTimeout = 60 * time.Second
const catalogueMaxBytes = 32 * 1024 * 1024
const catalogueRefresh = 24 * time.Hour
const catalogueRetry = 60 * time.Second

const catalogueRetryDelay = 500 * time.Millisecond

// CatalogueDependencies are the machine operations the model catalogue needs.
type CatalogueDependencies struct {
	Store       *store.Store
	Logger      types.Logger
	Runner      run.Runner
	BinaryStamp func(string) orchd.Optional[string]
	Now         func() time.Time
	Sleep       func(context.Context, time.Duration) error
}

type catalogueQuery struct {
	command string
	binary  orchd.Optional[string]
	bin     string
	argv    []string
	stdin   orchd.Optional[string]
}

// ModelCatalogue reads and refreshes the model list of each harness, one refresh at a time per harness.
type ModelCatalogue struct {
	ctx    context.Context
	deps   CatalogueDependencies
	mu     sync.Mutex
	stored map[string]types.StoredCatalogue
	active map[string]chan struct{}
}

// CreateModelCatalogue builds one model catalogue for one composed process. Its in-memory answers
// and in-flight queries are deliberately private to this instance.
func CreateModelCatalogue(ctx context.Context, _ types.OrchDir, deps CatalogueDependencies) *ModelCatalogue {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.Sleep == nil {
		deps.Sleep = func(ctx context.Context, delay time.Duration) error {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		}
	}
	return &ModelCatalogue{ctx: ctx, deps: deps, active: make(map[string]chan struct{})}
}

func (c *ModelCatalogue) query(bin string, argv []string, stdin orchd.Optional[string]) catalogueQuery {
	command := bin + " " + strings.Join(argv, " ")
	var stamp orchd.Optional[string]
	if c.deps.BinaryStamp != nil {
		stamp = c.deps.BinaryStamp(bin)
	}
	return catalogueQuery{command: command, binary: stamp, bin: bin, argv: append([]string{}, argv...), stdin: stdin}
}

func (c *ModelCatalogue) cataloguesLocked() error {
	if c.stored != nil {
		return nil
	}
	entries, err := c.deps.Store.ReadCatalogues(c.ctx)
	if err != nil {
		return err
	}
	c.stored = entries
	return nil
}

func (c *ModelCatalogue) stale(entry types.StoredCatalogue) bool {
	limit := catalogueRefresh
	if entry.Stdout == "" {
		limit = catalogueRetry
	}
	return c.deps.Now().Sub(time.UnixMilli(int64(entry.At))) >= limit
}

func (c *ModelCatalogue) cached(query catalogueQuery) (types.StoredCatalogue, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.cataloguesLocked(); err != nil {
		return types.StoredCatalogue{}, false, err
	}
	entry, ok := c.stored[query.command]
	if !ok || entry.Binary != query.binary {
		return types.StoredCatalogue{}, false, nil
	}
	return entry, true, nil
}

func (c *ModelCatalogue) record(query catalogueQuery, binary orchd.Optional[string], stdout string) error {
	entry := types.StoredCatalogue{Binary: binary, At: float64(c.deps.Now().UnixMilli()), Stdout: stdout}
	c.mu.Lock()
	if err := c.cataloguesLocked(); err != nil {
		c.mu.Unlock()
		return err
	}
	c.stored[query.command] = entry
	c.mu.Unlock()
	return c.deps.Store.WriteCatalogue(c.ctx, query.command, entry)
}

func (c *ModelCatalogue) execute(ctx context.Context, query catalogueQuery) (string, error) {
	if c.deps.Runner == nil {
		return "", fmt.Errorf("model catalogue runner is required")
	}
	input := ""
	if query.stdin.Set {
		input = query.stdin.Value
	}
	commandCtx, cancel := context.WithTimeout(ctx, catalogueTimeout)
	defer cancel()
	output, err := c.deps.Runner(commandCtx, run.Command{Name: query.bin, Args: query.argv, Input: input})
	if len(output) > catalogueMaxBytes {
		return "", fmt.Errorf("model catalogue output exceeds %d bytes", catalogueMaxBytes)
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("%s", strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return string(output), nil
}

func (c *ModelCatalogue) retry(ctx context.Context, query catalogueQuery) (string, error) {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		value, err := c.execute(ctx, query)
		if err == nil {
			return value, nil
		}
		last = err
		if attempt+1 < 2 {
			if sleepErr := c.deps.Sleep(ctx, catalogueRetryDelay); sleepErr != nil {
				return "", sleepErr
			}
		}
	}
	return "", last
}

func (c *ModelCatalogue) startQuery(ctx context.Context, query catalogueQuery) <-chan struct{} {
	c.mu.Lock()
	if running := c.active[query.command]; running != nil {
		c.mu.Unlock()
		return running
	}
	done := make(chan struct{})
	c.active[query.command] = done
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			delete(c.active, query.command)
			close(done)
			c.mu.Unlock()
		}()
		stdout, err := c.retry(ctx, query)
		if err == nil {
			c.report("models.record-failed", c.record(query, query.binary, stdout))
			return
		}
		answer, ok, cachedErr := c.cached(query)
		if cachedErr == nil {
			binary := query.binary
			if ok {
				binary = answer.Binary
				stdout = answer.Stdout
			}
			c.report("models.record-failed", c.record(query, binary, stdout))
		}
	}()
	return done
}

// Read returns a harness's cached model catalogue or asks it synchronously when no matching
// binary answer is stored. An unanswerable harness lists nothing rather than failing the caller.
func (c *ModelCatalogue) Read(bin string, argv []string, stdin orchd.Optional[string]) string {
	query := c.query(bin, argv, stdin)
	entry, ok, err := c.cached(query)
	if err == nil && ok {
		if c.stale(entry) {
			c.startQuery(c.ctx, query)
		}
		return entry.Stdout
	}
	stdout, queryErr := c.retry(c.ctx, query)
	if queryErr != nil {
		c.deps.Logger.Warn("models.catalogue-failed", orchlog.Text("command", query.command), orchlog.Text("bin", query.bin), orchlog.Err(queryErr))
		c.report("models.record-failed", c.record(query, query.binary, ""))
		return ""
	}
	c.report("models.record-failed", c.record(query, query.binary, stdout))
	return stdout
}

// report logs a catalogue write that failed where no caller waits on it: a background query, or a read
// that answers from the harness even when the store refuses the answer.
func (c *ModelCatalogue) report(event string, err error) {
	if err != nil {
		c.deps.Logger.Warn(event, orchlog.Err(err))
	}
}

// Warm reads a harness's catalogue into the store without blocking unrelated callers.
func (c *ModelCatalogue) Warm(ctx context.Context, bin string, argv []string, stdin orchd.Optional[string]) error {
	query := c.query(bin, argv, stdin)
	if !query.binary.Set {
		return nil
	}
	if _, ok, err := c.cached(query); err == nil && ok {
		return nil
	}
	<-c.startQuery(ctx, query)
	return nil
}

// Forget removes every answer, in memory and on disk.
func (c *ModelCatalogue) Forget() error {
	c.mu.Lock()
	c.stored = make(map[string]types.StoredCatalogue)
	c.mu.Unlock()
	if err := c.deps.Store.ClearCatalogues(c.ctx); err != nil {
		return fmt.Errorf("clear stored catalogues: %w", err)
	}
	return nil
}
