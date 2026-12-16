package links

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var CloseByPane = closeByPane

type CloseTarget = closeTarget
type NoRecordedProcess = noRecordedProcess

type LinkDetachedError = linkDetachedError

// HoldLinks builds a registry that holds links, attached in order.
func HoldLinks(order []string, links map[string]types.AgentLink) *Held {
	return &Held{links: links, order: order}
}

// NewLinkDetachedError builds the error for the key that holds no link.
func NewLinkDetachedError(key string) *linkDetachedError { return &linkDetachedError{key: key} }
