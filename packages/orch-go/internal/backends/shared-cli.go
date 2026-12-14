package backends

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CliCacheEntry is a cached CLI response and the time it was recorded.
type CliCacheEntry struct {
	At    float64 `json:"at"`
	Value any     `json:"value"`
}

// CliCacheLookup is either a cache hit or a cache miss.
type CliCacheLookup struct {
	Kind  string `json:"kind"`
	Key   string `json:"key"`
	Value any    `json:"value,omitempty"`
}

// FindFreshCacheEntry finds a cached response younger than ttlMs.
func FindFreshCacheEntry(now float64, cache map[string]CliCacheEntry, args []string, ttlMs float64) CliCacheLookup {
	key := strings.Join(args, " ")
	if cached, ok := cache[key]; ok && now-cached.At < ttlMs {
		return CliCacheLookup{Kind: "hit", Key: key, Value: cached.Value}
	}
	return CliCacheLookup{Kind: "miss", Key: key}
}

// CachedRead answers args from cache while its entry is younger than the plexer list cache, and
// otherwise calls read and caches what it returns. An error from read caches nothing.
func CachedRead(cache map[string]CliCacheEntry, now func() time.Time, args []string, read func() (json.RawMessage, error)) (json.RawMessage, error) {
	lookup := FindFreshCacheEntry(float64(now().UnixMilli()), cache, args, float64(config.PlexerTimeouts.ListCacheMs))
	if lookup.Kind == "hit" {
		cached, _ := lookup.Value.(json.RawMessage)
		return cached, nil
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
func GoneHandle[E error](deliver func() error, handle, plexer string, gone map[string]struct{}, code func(E) *string) error {
	if err := deliver(); err != nil {
		var target E
		if errors.As(err, &target) {
			if value := code(target); value != nil {
				if _, ok := gone[*value]; ok {
					return control.NewAgentGoneError(handle, plexer+" reports "+*value)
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
		return "", errors.New(BuildCommandFailure(label, args, ToolErrorDetail(ToolErrorRecord(err))))
	}
	return output, nil
}

// ParsePlexerJSON invokes a backend CLI's JSON reader and verifies its result type.
func ParsePlexerJSON[T any](command string, args []string, read func() (any, error)) (T, error) {
	var zero T
	value, err := read()
	if err != nil {
		return zero, err
	}
	parsed, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("%s %s answered an unexpected shape", command, strings.Join(args, " "))
	}
	return parsed, nil
}

// DefaultCliNow returns the supplied clock or the system clock.
func DefaultCliNow(now func() time.Time) func() time.Time {
	if now == nil {
		return time.Now
	}
	return now
}

// NewCliCache creates an empty read cache.
func NewCliCache() map[string]CliCacheEntry { return map[string]CliCacheEntry{} }

// BuildCommandFailure formats a failed command and its detail.
func BuildCommandFailure(command string, args []string, detail string) string {
	return fmt.Sprintf("%s %s failed: %s", command, strings.Join(args, " "), detail)
}

// CliSchema validates a decoded value and returns its parsed value and issue messages.
type CliSchema func(value any) (any, []string)

// ParseCliJson validates a CLI response and returns the parsed value, or an unexpected-shape error.
func ParseCliJson(value any, schema CliSchema, command string) (any, error) {
	parsed, issues := schema(value)
	if len(issues) != 0 {
		return nil, fmt.Errorf("%s answered an unexpected shape: %s", command, strings.Join(issues, ", "))
	}
	return parsed, nil
}
