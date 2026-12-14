// Package control holds prompts until the harness reports the prompt it took.
package control

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// TypedPrompt is a prompt orchd typed into a harness's input, held until the harness reports taking it.
type TypedPrompt struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

var typed = map[string][]*TypedPrompt{}

// ExpectEcho holds a prompt about to be typed into the target's input.
func ExpectEcho(target string, prompt TypedPrompt) {
	stored := prompt
	typed[target] = append(typed[target], &stored)
}

// TakeEcho takes the held prompt with the same normalized text, else the oldest.
func TakeEcho(target, submitted string) *TypedPrompt {
	held := typed[target]
	wanted := normalized(submitted)
	index := -1
	for i, candidate := range held {
		if normalized(candidate.Text) == wanted {
			index = i
			break
		}
	}
	if index < 0 && len(held) != 0 {
		index = 0
	}
	if index < 0 {
		return nil
	}
	prompt := held[index]
	rest := append(held[:index], held[index+1:]...)
	if len(rest) == 0 {
		delete(typed, target)
	} else {
		typed[target] = rest
	}
	return prompt
}

// EchoAwaited reports whether a typed prompt still waits for its echo.
func EchoAwaited(id string) bool {
	for _, held := range typed {
		for _, prompt := range held {
			if prompt.ID == id {
				return true
			}
		}
	}
	return false
}

// HeldPrompts returns prompts typed into a target's input that it has not reported taking.
func HeldPrompts(target string) []*TypedPrompt {
	prompts := typed[target]
	if prompts == nil {
		return []*TypedPrompt{}
	}
	return prompts
}

// ForgetEchoes drops every held prompt of an agent that is gone.
func ForgetEchoes(target string) {
	delete(typed, target)
}

func normalized(text string) string {
	var out strings.Builder
	space := false
	for _, char := range text {
		if js.IsSpace(char) {
			space = out.Len() != 0
			continue
		}
		if space {
			out.WriteByte(' ')
			space = false
		}
		out.WriteRune(char)
	}
	return out.String()
}
