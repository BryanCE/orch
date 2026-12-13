package policy

// NoRuling is why a call is refused when orchd gave no ruling: a gate that cannot rule lets nothing through.
const NoRuling = "orch could not rule on this tool call: orchd did not answer. Make the call again."
