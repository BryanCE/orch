// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type semver struct {
	major, minor, patch float64
	prerelease          string
}

// jsSpaceClass lists the characters JavaScript's trim and \s match, as the body of a regexp character class.
const jsSpaceClass = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

var semverPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)
var versionTokenPattern = regexp.MustCompile(`(?:^|[` + jsSpaceClass + `]|\bv)(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)`)
var rangeTermPattern = regexp.MustCompile(`^(<=|>=|<|>|=)?v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$`)
var numericIdentifierPattern = regexp.MustCompile(`^\d+$`)

// isJSSpace reports whether r is a character JavaScript's trim and \s treat as whitespace.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// digitsValue converts a run of ASCII digits the way JavaScript's Number does.
// The input is digits only, so the sole possible error is ErrRange, where ParseFloat returns the same
// infinity Number returns.
func digitsValue(digits string) float64 {
	value, _ := strconv.ParseFloat(digits, 64)
	return value
}

func parseSemver(value string) (semver, bool) {
	match := semverPattern.FindStringSubmatch(strings.TrimFunc(value, isJSSpace))
	if match == nil {
		return semver{}, false
	}
	return semver{digitsValue(match[1]), digitsValue(match[2]), digitsValue(match[3]), match[4]}, true
}

// ExtractVersion parses the first semver token from a plexer --version response.
func ExtractVersion(output string) *string {
	match := versionTokenPattern.FindStringSubmatch(strings.TrimFunc(output, isJSSpace))
	if match == nil {
		return nil
	}
	return &match[1]
}

// CompareVersions returns the difference between two numeric semver values, negative when left sorts
// first, zero when they are equal and positive when left sorts last. Build metadata is ignored.
// Numeric parts subtract, a numeric prerelease part sorts before a text part, and two text parts
// compare by byte order, which is code point order for the ASCII the semver grammar allows.
func CompareVersions(left, right string) (int, error) {
	a, okA := parseSemver(left)
	b, okB := parseSemver(right)
	if !okA || !okB {
		bad := right
		if !okA {
			bad = left
		}
		return 0, fmt.Errorf("invalid semantic version: %s", bad)
	}
	for _, pair := range [][2]float64{{a.major, b.major}, {a.minor, b.minor}, {a.patch, b.patch}} {
		if pair[0] != pair[1] {
			return int(pair[0] - pair[1]), nil
		}
	}
	if a.prerelease == "" && b.prerelease != "" {
		return 1, nil
	}
	if a.prerelease != "" && b.prerelease == "" {
		return -1, nil
	}
	if a.prerelease == b.prerelease {
		return 0, nil
	}
	aa, bb := strings.Split(a.prerelease, "."), strings.Split(b.prerelease, ".")
	for i := 0; i < len(aa) || i < len(bb); i++ {
		if i == len(aa) {
			return -1, nil
		}
		if i == len(bb) {
			return 1, nil
		}
		x, y := aa[i], bb[i]
		if x == y {
			continue
		}
		numericX := numericIdentifierPattern.MatchString(x)
		numericY := numericIdentifierPattern.MatchString(y)
		if numericX && numericY {
			return int(digitsValue(x) - digitsValue(y)), nil
		}
		if numericX != numericY {
			if numericX {
				return -1, nil
			}
			return 1, nil
		}
		if x < y {
			return -1, nil
		}
		return 1, nil
	}
	return 0, nil
}

// VersionInRange evaluates the explicit range grammar an integration states its floor in.
func VersionInRange(version, value string) bool {
	if _, ok := parseSemver(version); !ok {
		return false
	}
	for _, term := range strings.FieldsFunc(value, isJSSpace) {
		match := rangeTermPattern.FindStringSubmatch(term)
		if match == nil {
			return false
		}
		comparison, err := CompareVersions(version, match[2])
		if err != nil {
			return false
		}
		switch match[1] {
		case ">=":
			if comparison < 0 {
				return false
			}
		case "<=":
			if comparison > 0 {
				return false
			}
		case ">":
			if comparison <= 0 {
				return false
			}
		case "<":
			if comparison >= 0 {
				return false
			}
		default:
			if comparison != 0 {
				return false
			}
		}
	}
	return true
}
