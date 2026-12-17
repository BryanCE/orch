// Package assets holds the files orch-go embeds: help text, packaged skills and the WSL toast script.
package assets

import "embed"

// Files holds the help text, the packaged skills and the WSL toast script.
//
//go:embed help skills scripts
var Files embed.FS
