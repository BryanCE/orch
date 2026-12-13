// Package shared contains shared agent identity helpers.
package shared

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

const agentIDAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
const agentIDLength = 10

// MintAgentId mints one opaque agent id. Unique per spawn, stable for the agent's life. The only place an AgentId is made rather than read back.
func MintAgentId() (string, error) {
	bytes := make([]byte, agentIDLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	id := make([]byte, agentIDLength)
	for index, value := range bytes {
		id[index] = agentIDAlphabet[int(value)%len(agentIDAlphabet)]
	}
	result := string(id)
	if !IsAgentId(result) {
		return "", fmt.Errorf("minted a malformed agent id: %s", result)
	}
	return result, nil
}

// IsAgentId is true when value has the shape of a minted id: the guard for an id off the wire, an environment variable or a directory name, where nothing else vouches for it.
func IsAgentId(value any) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	matched, err := regexp.MatchString(orchd.AgentIDPattern, text)
	return err == nil && matched
}

// AgentIdFromRow returns an agent id read back from the store row that holds it.
func AgentIdFromRow(value string) (string, error) {
	if value == "" || strings.TrimSpace(value) != value {
		encoded, _ := json.Marshal(value)
		return "", fmt.Errorf("not an agent id: %s", encoded)
	}
	return value, nil
}
