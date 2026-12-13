// Package cli handles the attach detach key.
package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// DetachKeyPattern is a control chord as the attach.detach_key setting spells it.
const DetachKeyPattern = `(?i)^ctrl-[a-z@[\\\]^_]$`

var detachKeyPattern = regexp.MustCompile(DetachKeyPattern)

// DetachByte maps a control chord to the byte a raw terminal sends.
func DetachByte(chord string) (byte, error) {
	if !detachKeyPattern.MatchString(chord) {
		return 0, detachKeyError(chord)
	}
	letter := strings.ToUpper(chord[len("ctrl-"):])[0]
	return letter & 0x1f, nil
}

func detachKeyError(chord string) error {
	quoted, err := json.Marshal(chord)
	if err != nil {
		return fmt.Errorf("a detach key is ctrl- and one of a-z @ [ \\\\ ] ^ _, not %q", chord)
	}
	return fmt.Errorf("a detach key is ctrl- and one of a-z @ [ \\\\ ] ^ _, not %s", quoted)
}

// SplitAtDetach splits one keyboard read at its detach key.
func SplitAtDetach(chunk []byte, detach byte) ([]byte, bool) {
	for index, value := range chunk {
		if value == detach {
			return chunk[:index], true
		}
	}
	return chunk, false
}
