package backends

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/config"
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
