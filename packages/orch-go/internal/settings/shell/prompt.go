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
	var change orchd.PromptChange
	if err := change.FromPromptChange0(orchd.PromptChangeList{Kind: orchd.PromptChange0Kind("list")}); err != nil {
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
	if picked == addChoice {
		text, err := AskValue(ctx, session, "entry text", "", stringPointer("Never pass --model."), nil)
		if err != nil || text == nil {
			return err
		}
		entry := settings.PromptEntryFromText(*text)
		if entry != nil {
			return ApplyPrompts(ctx, session, promptAddChange(string(*entry)), func(listed orchd.PromptEntriesResult) string {
				return "entry added to " + listed.File.Path
			})
		}
		return nil
	}
	if picked == nameFileChoice {
		file, err := AskValue(ctx, session, "file path (made if missing)", "", stringPointer("~/notes/agent-rules.md"), nil)
		if err != nil || file == nil {
			return err
		}
		base, err := os.Getwd()
		if err != nil {
			return err
		}
		return ApplyPrompts(ctx, session, promptSetChange(*file, base), func(listed orchd.PromptEntriesResult) string {
			return settings.APPEND_SYSTEM_KEY + " reads " + listed.File.Path
		})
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
	return ApplyPrompts(ctx, session, promptRemoveChange(int64(position)), func(orchd.PromptEntriesResult) string {
		return "entry " + strconv.Itoa(position) + " removed"
	})
}

func promptAddChange(entry string) orchd.PromptChange {
	var change orchd.PromptChange
	if err := change.FromPromptChange1(orchd.PromptChangeAdd{Kind: orchd.PromptChange1Kind("add"), Entry: entry}); err != nil {
		panic(err)
	}
	return change
}

func promptRemoveChange(position int64) orchd.PromptChange {
	var change orchd.PromptChange
	if err := change.FromPromptChange2(orchd.PromptChangeRemove{Kind: orchd.PromptChange2Kind("remove"), Position: position}); err != nil {
		panic(err)
	}
	return change
}

func promptSetChange(value, base string) orchd.PromptChange {
	var change orchd.PromptChange
	if err := change.FromPromptChange4(orchd.PromptChangeSet{Kind: orchd.PromptChange4Kind("set"), Value: value, Base: &base}); err != nil {
		panic(err)
	}
	return change
}

// EditPrompt adds and removes prompt entries, or names another file, until Escape leaves the menu.
func EditPrompt(ctx context.Context, session *Session) error {
	for {
		menu, err := promptMenu(ctx, session)
		if err != nil {
			return err
		}
		picked, err := AskChoice(ctx, session, menu.choices, nil, menu.notes)
		if err != nil {
			return err
		}
		if picked == nil {
			ReloadRows(session, settings.APPEND_SYSTEM_KEY)
			return nil
		}
		if err := runPick(ctx, session, *picked); err != nil {
			return err
		}
	}
}
