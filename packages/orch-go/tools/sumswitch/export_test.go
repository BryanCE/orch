package sumswitch

// CheckRoot loads the module at root and runs the rule on it.
var CheckRoot = check

// NewScan starts a scan of the loaded packages.
var NewScan = newScan

// FindingsOf is the findings of a scan over the module at root.
var FindingsOf = (*scan).findings
