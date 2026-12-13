// Package tui holds terminal-screen control strings and styling.
package tui

import "strings"

const asciiESC = 27
const asciiETX = 3

var csi = string(rune(asciiESC)) + "["

// EnterAltScreen switches to the alternate screen and hides the cursor.
var EnterAltScreen = csi + "?1049h" + csi + "?25l"

// ExitAltScreen leaves the alternate screen and shows the cursor.
var ExitAltScreen = csi + "?1049l" + csi + "?25h"

// ClearScreen hides the cursor and clears the screen.
var ClearScreen = csi + "?25l" + csi + "H" + csi + "2J"

// CtrlC is the ASCII end-of-text byte.
var CtrlC = string(rune(asciiETX))

// Dim applies dim styling with a targeted reset so surrounding terminal styles survive.
func Dim(text string) string { return strings.Join([]string{csi + "2m", text, csi + "22m"}, "") }
