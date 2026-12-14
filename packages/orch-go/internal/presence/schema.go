// Package presence owns the presence schema and append-only history helpers.
package presence

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// The one presence status.json schema stamp.
const presence_schema = 1

// The status history file name.
const status_log_file = orchd.PresenceFilesStatusLog

// The agent result history file name.
const results_file = orchd.PresenceFilesResults

// The control outcome history file name.
const outcomes_file = orchd.PresenceFilesOutcomes

// The council score history file name.
const scores_file = orchd.PresenceFilesScores
