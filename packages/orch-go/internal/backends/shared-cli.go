package backends

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CliCacheEntry is a cached CLI response and the time it was recorded.
type CliCacheEntry struct {
	At    float64         `json:"at"`
	Value json.RawMessage `json:"value"`
}

// cliCacheLookup is either a cache hit or a cache miss.
type cliCacheLookup struct {
	Kind  string          `json:"kind"`
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value,omitempty"`
}

// findFreshCacheEntry finds a cached response younger than ttlMs.
func findFreshCacheEntry(now float64, cache map[string]CliCacheEntry, args []string, ttlMs float64) cliCacheLookup {
	key := strings.Join(args, " ")
	if cached, ok := cache[key]; ok && now-cached.At < ttlMs {
		return cliCacheLookup{Kind: "hit", Key: key, Value: cached.Value}
	}
	return cliCacheLookup{Kind: "miss", Key: key}
}

// CachedRead answers args from cache while its entry is younger than the plexer list cache, and
// otherwise calls read and caches what it returns. An error from read caches nothing.
func CachedRead(cache map[string]CliCacheEntry, now func() time.Time, args []string, read func() (json.RawMessage, error)) (json.RawMessage, error) {
	lookup := findFreshCacheEntry(float64(now().UnixMilli()), cache, args, float64(PlexerListCacheMs))
	if lookup.Kind == "hit" {
		return lookup.Value, nil
	}
	value, err := read()
	if err != nil {
		return nil, err
	}
	cache[lookup.Key] = CliCacheEntry{At: float64(now().UnixMilli()), Value: value}
	return value, nil
}

// BuildCommandFailure formats a failed command and its detail.
// PlexerEnvArgs turns an environment into sorted name=value flags.
func PlexerEnvArgs(flag string, env map[string]string) []string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	slices.Sort(names)
	args := make([]string, 0, 2*len(names))
	for _, name := range names {
		args = append(args, flag, name+"="+env[name])
	}
	return args
}

// GoneHandle runs deliver and reports its failure as the agent gone when the plexer's error, read by code, carries one of the gone codes; any other failure is returned as it is.
func GoneHandle[E error](deliver func() error, handle, plexer string, gone map[string]struct{}, code func(E) orchd.Optional[string]) error {
	if err := deliver(); err != nil {
		var target E
		if errors.As(err, &target) {
			if value := code(target); value.Set {
				if _, ok := gone[value.Value]; ok {
					return control.NewAgentGoneError(handle, plexer+" reports "+value.Value)
				}
			}
		}
		return err
	}
	return nil
}

// RunPlexer runs a plexer command and formats executor failures consistently.
func RunPlexer(ctx context.Context, executor PlexerExecutor, binary, label string, args []string, ms int, policy types.RetryPolicy) (string, error) {
	output, err := executor(ctx, binary, args, PlexerExecOptions(ms), policy)
	if err != nil {
		return "", errors.New(BuildCommandFailure(label, args, ToolErrorDetail(ToolErrorRecordFromError(err))))
	}
	return output, nil
}

// DecodeJSONOutput reads a backend CLI's whole output as one JSON value.
func DecodeJSONOutput(output string) (json.RawMessage, error) {
	var value json.RawMessage
	if err := json.Unmarshal([]byte(output), &value); err != nil {
		return nil, err
	}
	return value, nil
}

// ReadCliJSON runs a backend CLI read with args and parses its JSON answer as the schema's type.
// label names the CLI in the unexpected-shape error.
func ReadCliJSON[T any](read func([]string) (json.RawMessage, error), label string, args []string, schema func(json.RawMessage) (T, error)) (T, error) {
	var zero T
	raw, err := read(args)
	if err != nil {
		return zero, err
	}
	parsed, err := schema(raw)
	if err != nil {
		command := strings.Join(append([]string{label}, args...), " ")
		return zero, fmt.Errorf("%s answered an unexpected shape: %w", command, err)
	}
	return parsed, nil
}

// BuildCommandFailure formats a failed command and its detail.
func BuildCommandFailure(command string, args []string, detail string) string {
	return fmt.Sprintf("%s %s failed: %s", command, strings.Join(args, " "), detail)
}
