package close

type CloseOutcome = closeOutcome

var ReportClose = reportClose

// NewCloseSweep builds the sweep of one close: its outcomes and the agents it closed.
func NewCloseSweep(results []closeOutcome, closed []string) closeSweep {
	return closeSweep{results: results, closed: closed}
}

// NewCloseFlags builds the close flags a report reads.
func NewCloseFlags(all, stream, json bool) closeFlags {
	return closeFlags{all: all, stream: stream, json: json}
}
