package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SessionLaunch is what a launch asks of the session: its model and thinking level, and the variables its tools run with.
type SessionLaunch struct {
	Model    *string              `json:"model,omitempty"`
	Thinking *types.ThinkingLevel `json:"thinking,omitempty"`
	Env      map[string]string    `json:"env"`
}

// ModelRef is a model as opencode's API takes it.
type modelRef struct {
	ProviderID string `json:"providerID"`
	ID         string `json:"id"`
	Variant    string `json:"variant,omitempty"`
}

// PermissionOptions are the replies orch offers for a permission ask, in opencode's reply vocabulary.
var permissionOptions = []orchd.QuestionOption{
	{Id: "once", Label: "Allow once", Kind: orchd.AllowOnce},
	{Id: "always", Label: "Always allow", Kind: orchd.AllowAlways},
	{Id: "reject", Label: "Reject", Kind: orchd.RejectOnce},
}

// IdleOutcomes maps how an idle message closes a turn in presence terms.
var idleOutcomes = map[string]orchd.AgentState{"succeeded": orchd.AgentStateDone, "failed": orchd.AgentStateError, "interrupted": orchd.AgentStateAborted}

func variantName(level types.ThinkingLevel) string {
	if level == types.ThinkingLevelOff {
		return "none"
	}
	return string(level)
}

func parseModel(spec string) (modelRef, error) {
	slash := strings.IndexByte(spec, '/')
	if slash <= 0 || slash == len(spec)-1 {
		return modelRef{}, fmt.Errorf("opencode names a model provider/model; %s is not one", spec)
	}
	return modelRef{ProviderID: spec[:slash], ID: spec[slash+1:]}, nil
}

func dataList(response any) []map[string]any {
	outer, ok := response.(map[string]any)
	if !ok {
		return nil
	}
	items, ok := outer["data"].([]any)
	if !ok {
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if record, ok := item.(map[string]any); ok {
			result = append(result, record)
		}
	}
	return result
}

func toolArgument(input any) string {
	record, ok := input.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"command", "path", "filePath", "pattern", "url", "query"} {
		if value := text.TextValue(record[key]); value != nil {
			return *value
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func toolText(content any) string                 { return contentText(content) }
func assistantText(message map[string]any) string { return contentText(message["content"]) }

func contentText(content any) string {
	parts, ok := content.([]any)
	if !ok {
		return ""
	}
	var texts []string
	for _, part := range parts {
		record, ok := part.(map[string]any)
		if !ok || record["type"] != "text" {
			continue
		}
		value := text.TextValue(record["text"])
		if value == nil {
			texts = append(texts, "")
		} else {
			texts = append(texts, *value)
		}
	}
	return strings.Join(texts, "\n")
}

func launchModel(ctx context.Context, server OpencodeServer, spec string, thinking *types.ThinkingLevel, openContext types.SessionOpenContext) (modelRef, error) {
	ref, err := parseModel(spec)
	if err != nil {
		return modelRef{}, err
	}
	wait := time.Duration(openContext.Settings.Timeouts.ServerReadyMS) * time.Millisecond
	poll := time.Duration(openContext.Settings.Timeouts.SpawnAttachPollMS) * time.Millisecond
	deadline := time.Now().Add(wait)
	for {
		response, callErr := server.Call(ctx, "GET", "/api/model", nil)
		if callErr != nil {
			return modelRef{}, callErr
		}
		models := dataList(response)
		for _, model := range models {
			if model["providerID"] != ref.ProviderID || model["id"] != ref.ID {
				continue
			}
			if thinking == nil {
				return ref, nil
			}
			var variants []string
			if list, ok := model["variants"].([]any); ok {
				for _, variant := range list {
					if record, ok := variant.(map[string]any); ok {
						if id, ok := record["id"].(string); ok {
							variants = append(variants, id)
						}
					}
				}
			}
			variant := variantName(*thinking)
			for _, offered := range variants {
				if offered == variant {
					ref.Variant = variant
					return ref, nil
				}
			}
			if openContext.Logger != nil {
				modelJSON, _ := json.Marshal(spec)
				thinkingJSON, _ := json.Marshal(*thinking)
				variantsJSON, _ := json.Marshal(strings.Join(variants, ", "))
				openContext.Logger.Warn("opencode.thinking-not-offered", map[string]types.LogValue{"model": modelJSON, "thinking": thinkingJSON, "variants": variantsJSON}, nil)
			}
			return ref, nil
		}
		if !time.Now().Before(deadline) {
			offered := make([]string, 0, len(models))
			for _, model := range models {
				offered = append(offered, fmt.Sprintf("%v/%v", model["providerID"], model["id"]))
			}
			return modelRef{}, fmt.Errorf("opencode offers no model %s; it offers %s", spec, strings.Join(offered, ", "))
		}
		timer := time.NewTimer(poll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return modelRef{}, ctx.Err()
		case <-timer.C:
		}
	}
}

func sessionPath(sessionID, suffix string) string {
	return "/api/session/" + url.PathEscape(sessionID) + suffix
}

// OpenSessionOn creates a session or checks the recorded one exists, then applies its model and variables.
func OpenSessionOn(ctx context.Context, server OpencodeServer, open types.SessionOpen, launch SessionLaunch, openContext types.SessionOpenContext) (string, error) {
	var model *modelRef
	if launch.Model != nil {
		resolved, err := launchModel(ctx, server, *launch.Model, launch.Thinking, openContext)
		if err != nil {
			return "", err
		}
		model = &resolved
	}
	var sessionID string
	switch request := open.(type) {
	case types.SessionOpenNew:
		body := map[string]any{"location": map[string]string{"directory": request.Cwd}}
		if model != nil {
			body["model"] = model
		}
		created, err := server.Call(ctx, "POST", "/api/session", body)
		if err != nil {
			return "", err
		}
		data, err := DataOf(created, "session create")
		if err != nil {
			return "", err
		}
		id := text.TextValue(data["id"])
		if id == nil {
			return "", fmt.Errorf("opencode created a session without an id")
		}
		sessionID = *id
	case types.SessionOpenExisting:
		if _, err := server.Call(ctx, "GET", sessionPath(request.SessionId, ""), nil); err != nil {
			return "", err
		}
		sessionID = request.SessionId
		if model != nil {
			if _, err := server.Call(ctx, "POST", sessionPath(sessionID, "/model"), map[string]any{"model": model}); err != nil {
				return "", err
			}
		}
	default:
		return "", fmt.Errorf("unknown session open kind %T", open)
	}
	if _, err := server.Call(ctx, "PUT", sessionPath(sessionID, "/environment"), map[string]any{"variables": launch.Env}); err != nil {
		return "", err
	}
	return sessionID, nil
}
