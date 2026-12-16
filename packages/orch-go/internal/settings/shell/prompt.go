package shell

import (
	"context"
	"os"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

const addChoice = "add an entry"
const nameFileChoice = "use another file"
const removePrefix = "remove "

type promptMenuResult struct {
	choices []string
	notes   map[string]string
}

func promptMenu(ctx context.Context, session *Session) (promptMenuResult, error) {
	change, err := orchd.NewPromptChangeList(orchd.PromptChangeList{Kind: orchd.PromptChangeListKind("list")})
	if err != nil {
		return promptMenuResult{}, err
	}
	listed, err := session.Layers.Prompts(ctx, change)
	if err != nil {
		return promptMenuResult{}, err
	}
	removals := make([]string, 0, len(listed.Entries))
	notes := map[string]string{
		addChoice:      "to " + listed.File.Path,
		nameFileChoice: promptCount(len(listed.Entries)) + " in " + listed.File.Path + " now",
	}
	for index, entry := range listed.Entries {
		choice := removePrefix + strconv.Itoa(index+1)
		removals = append(removals, choice)
		notes[choice] = notify.OneLine(entry)
	}
	choices := []string{addChoice, nameFileChoice}
	choices = append(choices, removals...)
	return promptMenuResult{choices: choices, notes: notes}, nil
}

func promptCount(count int) string {
	unit := "entries"
	if count == 1 {
		unit = "entry"
	}
	return strconv.Itoa(count) + " " + unit
}

func runPick(ctx context.Context, session *Session, picked string) error {
	switch picked {
	case addChoice:
		return addPromptEntry(ctx, session)
	case nameFileChoice:
		return namePromptFile(ctx, session)
	}
	positionText := picked
	if len(positionText) > len(removePrefix) {
		positionText = positionText[len(removePrefix):]
	} else {
		positionText = ""
	}
	position, err := strconv.Atoi(positionText)
	if err != nil {
		position = 0
	}
	change, err := promptRemoveChange(int64(position))
	if err != nil {
		return err
	}
	return applyPrompts(ctx, session, change, func(orchd.PromptEntriesResult) string {
		return "entry " + strconv.Itoa(position) + " removed"
	})
}

// addPromptEntry asks for an entry's text and adds it to the prompt file.
func addPromptEntry(ctx context.Context, session *Session) error {
	label := "entry text"
	text, err := askValue(ctx, session, label, "", orchd.Some("Never pass --model."), blankRefusal(label))
	if err != nil || !text.Set {
		return err
	}
	entry := settings.PromptEntryFromText(text.Value)
	if entry == nil {
		return nil
	}
	change, err := promptAddChange(string(*entry))
	if err != nil {
		return err
	}
	return applyPrompts(ctx, session, change, func(listed orchd.PromptEntriesResult) string {
		return "entry added to " + listed.File.Path
	})
}

// namePromptFile asks for the file the prompt entries live in and records it.
func namePromptFile(ctx context.Context, session *Session) error {
	label := "file path (made if missing)"
	file, err := askValue(ctx, session, label, "", orchd.Some("~/notes/agent-rules.md"), blankRefusal(label))
	if err != nil || !file.Set {
		return err
	}
	base, err := os.Getwd()
	if err != nil {
		return err
	}
	change, err := promptSetChange(file.Value, base)
	if err != nil {
		return err
	}
	return applyPrompts(ctx, session, change, func(listed orchd.PromptEntriesResult) string {
		return settings.APPEND_SYSTEM_KEY + " reads " + listed.File.Path
	})
}

func promptAddChange(entry string) (orchd.PromptChange, error) {
	return orchd.NewPromptChangeAdd(orchd.PromptChangeAdd{Kind: orchd.PromptChangeAddKind("add"), Entry: entry})
}

func promptRemoveChange(position int64) (orchd.PromptChange, error) {
	return orchd.NewPromptChangeRemove(orchd.PromptChangeRemove{Kind: orchd.PromptChangeRemoveKind("remove"), Position: position})
}

func promptSetChange(value, base string) (orchd.PromptChange, error) {
	return orchd.NewPromptChangeSet(orchd.PromptChangeSet{Kind: orchd.PromptChangeSetKind("set"), Value: value, Base: orchd.Some(base)})
}

// editPrompt adds and removes prompt entries, or names another file, until Escape leaves the menu.
func editPrompt(ctx context.Context, session *Session) error {
	for {
		menu, err := promptMenu(ctx, session)
		if err != nil {
			return err
		}
		picked, err := askChoice(ctx, session, menu.choices, nil, menu.notes)
		if err != nil {
			return err
		}
		if picked == nil {
			return ReloadRows(session, settings.APPEND_SYSTEM_KEY)
		}
		if err := runPick(ctx, session, *picked); err != nil {
			return err
		}
	}
}
