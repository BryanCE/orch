// Package shared contains helpers shared across orch packages.
package shared

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// CodeHash returns the leading length hexadecimal characters of a file's SHA-256 digest.
func CodeHash(path string, length int) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:length], nil
}
