// Package tui holds terminal-screen control strings and styling.
package tui

import "strings"

const csi = "\x1b["

// EnterAltScreen switches to the alternate screen and hides the cursor.
const EnterAltScreen = csi + "?1049h" + csi + "?25l"

// ExitAltScreen leaves the alternate screen and shows the cursor.
const ExitAltScreen = csi + "?1049l" + csi + "?25h"

// ClearScreen hides the cursor and clears the screen.
const ClearScreen = csi + "?25l" + csi + "H" + csi + "2J"

// CtrlC is the ASCII end-of-text byte.
const CtrlC = "\x03"

// Dim applies dim styling with a targeted reset so surrounding terminal styles survive.
func Dim(text string) string { return strings.Join([]string{csi + "2m", text, csi + "22m"}, "") }
