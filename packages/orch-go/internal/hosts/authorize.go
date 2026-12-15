package hosts

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// AuthorizeStep is the instruction for a person to authorize orch's key by hand.
type authorizationStep struct {
	Where   string `json:"where"`
	Command string `json:"command"`
}

// AnnouncesWindows reports whether an SSH server banner names Windows OpenSSH.
func AnnouncesWindows(banner *string) bool {
	return banner != nil && strings.Contains(*banner, "OpenSSH_for_Windows")
}

func landsInWindows(host orchd.Host) bool {
	return host.Shell != nil && (*host.Shell == types.HostShellWsl || *host.Shell == types.HostShellWindows)
}

func keyBody(publicKey string) string {
	fields := js.Fields(publicKey)
	if len(fields) > 1 {
		return fields[1]
	}
	return publicKey
}

func powershellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }

func windowsLocateOrch(host orchd.Host) []string {
	if host.Shell != nil && *host.Shell == types.HostShellWindows {
		return []string{"$o=(Get-Command orch -ErrorAction SilentlyContinue).Source"}
	}
	return []string{"$s=((wsl.exe -e getent passwd (wsl.exe -e id -un)) -split ':')[6]", "$k=$k.Replace(" + powershellQuote(loginShellSlot) + ",$s)", "$o=wsl.exe -e $s -lic 'command -v orch' 2>$null | Select-Object -Last 1"}
}

// AuthorizedKeysLine builds the forced authorized_keys entry for orch.
func AuthorizedKeysLine(host orchd.Host, publicKey string, origin orchd.HostId) (string, error) {
	forced, err := RemoteOrchCommand(host, []string{"host", "serve", "--origin", string(origin)})
	if err != nil {
		return "", err
	}
	forced = strings.ReplaceAll(strings.ReplaceAll(forced, `\`, `\\`), `"`, `\"`)
	return `restrict,command="` + forced + `" ` + publicKey, nil
}

func windowsCommand(host orchd.Host, publicKey string, origin orchd.HostId) (string, error) {
	key, err := AuthorizedKeysLine(host, publicKey, origin)
	if err != nil {
		return "", err
	}
	lines := []string{"$ProgressPreference='SilentlyContinue'", "$k=" + powershellQuote(key), "$b=" + powershellQuote(keyBody(publicKey))}
	lines = append(lines, windowsLocateOrch(host)...)
	lines = append(lines,
		`if ((Get-LocalGroupMember Administrators).Name -like "*\$env:USERNAME") { $f="$env:ProgramData\ssh\administrators_authorized_keys" } else { New-Item -ItemType Directory -Force "$HOME\.ssh" | Out-Null; $f="$HOME\.ssh\authorized_keys" }`,
		`$rest=@(); if (Test-Path $f) { $rest=@(Get-Content $f | Where-Object { $_ -notlike "*$b*" }) }`,
		"Set-Content $f ($rest + $k)",
		"if ($f -like '*administrators_authorized_keys') { icacls $f /inheritance:r /grant Administrators:F /grant SYSTEM:F | Out-Null }",
		`"`+shared.AuthorizedReport+`"`, `"`+shared.OrchReport+`$o"`)
	return strings.Join(lines, "; "), nil
}

func posixCommand(host orchd.Host, publicKey string, origin orchd.HostId) (string, error) {
	key, err := AuthorizedKeysLine(host, publicKey, origin)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{
		`s="$SHELL"; k=$(printf '%s' ` + util.ShellQuote(key) + ` | sed "s|` + loginShellSlot + `|$s|"); f="$HOME/.ssh/authorized_keys"`,
		`mkdir -p "$HOME/.ssh" && chmod 700 "$HOME/.ssh" && touch "$f"`,
		`{ grep -vF ` + util.ShellQuote(keyBody(publicKey)) + ` "$f" || true; } > "$f.orch" && printf '%s\n' "$k" >> "$f.orch" && mv "$f.orch" "$f" && chmod 600 "$f"`,
		`echo "` + shared.AuthorizedReport + `"`,
		`echo "` + shared.OrchReport + `$("$s" -lic 'command -v orch' </dev/null 2>/dev/null | tail -n 1)"`,
	}, "; "), nil
}

func authorizeScript(host orchd.Host, publicKey string, origin orchd.HostId) (string, error) {
	if landsInWindows(host) {
		return windowsCommand(host, publicKey, origin)
	}
	return posixCommand(host, publicKey, origin)
}

func authorizeRemoteCommand(host orchd.Host, publicKey string, origin orchd.HostId) (string, error) {
	script, err := authorizeScript(host, publicKey, origin)
	if err != nil {
		return "", err
	}
	if landsInWindows(host) {
		return "powershell -NoProfile -NonInteractive -EncodedCommand " + base64.StdEncoding.EncodeToString(utf16LE(script)), nil
	}
	return "sh -c " + util.ShellQuote(script), nil
}

func utf16LE(value string) []byte {
	units := []uint16{}
	for _, r := range value {
		if r <= 0xffff {
			units = append(units, uint16(r))
			continue
		}
		r -= 0x10000
		units = append(units, uint16(0xd800+(r>>10)), uint16(0xdc00+(r&0x3ff)))
	}
	out := make([]byte, len(units)*2)
	for i, unit := range units {
		out[i*2], out[i*2+1] = byte(unit), byte(unit>>8)
	}
	return out
}

// AuthorizeArgv returns the arguments for the one-time SSH authorization command.
func AuthorizeArgv(orchDir types.OrchDir, host orchd.Host, links LinkSshSettings, publicKey string, origin orchd.HostId) ([]string, error) {
	command, err := authorizeRemoteCommand(host, publicKey, origin)
	if err != nil {
		return nil, err
	}
	files := OrchSshFiles(orchDir)
	argv := []string{"-o", `UserKnownHostsFile="` + files.KnownHosts + `"`, "-o", "StrictHostKeyChecking=yes", "-o", "ConnectTimeout=" + itoa(links.ConnectTimeoutS)}
	if host.Port != nil {
		argv = append(argv, "-p", itoa(*host.Port))
	}
	return append(argv, "--", host.Dest, command), nil
}

// AuthorizeStep returns the command a person can run to authorize orch's key by hand.
func AuthorizeStep(host orchd.Host, publicKey string, origin orchd.HostId) (authorizationStep, error) {
	command, err := authorizeScript(host, publicKey, origin)
	if err != nil {
		return authorizationStep{}, err
	}
	where := "a terminal"
	if landsInWindows(host) {
		where = "PowerShell as Administrator"
	}
	return authorizationStep{Where: where, Command: command}, nil
}

func itoa(value int64) string { return strconv.FormatInt(value, 10) }
