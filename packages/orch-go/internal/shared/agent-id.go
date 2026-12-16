// Package shared contains shared agent identity helpers.
package shared

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const agentIDAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
const agentIDLength = 10

// MintRandomID mints length characters selected from alphabet using cryptographic randomness.
func MintRandomID(length int, alphabet string) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	id := make([]byte, length)
	for index, value := range bytes {
		id[index] = alphabet[int(value)%len(alphabet)]
	}
	return string(id), nil
}

// MintAgentId mints one opaque agent id. Unique per spawn, stable for the agent's life. The only place an AgentId is made rather than read back.
func MintAgentId() (string, error) {
	result, err := MintRandomID(agentIDLength, agentIDAlphabet)
	if err != nil {
		return "", err
	}
	if !IsAgentId(result) {
		return "", fmt.Errorf("minted a malformed agent id: %s", result)
	}
	return result, nil
}

// IsAgentId is true when text has the shape of a minted id: the guard for an id off the wire, an environment variable or a directory name, where nothing else vouches for it.
func IsAgentId(text string) bool {
	matched, err := regexp.MatchString(orchd.AgentIDPattern, text)
	return err == nil && matched
}

// AgentIdFromRow returns an agent id read back from the store row that holds it.
func AgentIdFromRow(value string) (string, error) {
	if value == "" || js.Trim(value) != value {
		encoded, _ := json.Marshal(value)
		return "", fmt.Errorf("not an agent id: %s", encoded)
	}
	return value, nil
}

// AgentLogger is logger bound to the agent key names, or logger itself when key is no agent id.
func AgentLogger(logger types.Logger, key string) types.Logger {
	if IsAgentId(key) {
		return logger.ForAgent(types.AgentId(key))
	}
	return logger
}
