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

var semverPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)
var versionTokenPattern = regexp.MustCompile(`(?:^|\s|\bv)(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)`)
var rangeTermPattern = regexp.MustCompile(`^(<=|>=|<|>|=)?v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$`)

func parseSemver(value string) (semver, bool) {
	match := semverPattern.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return semver{}, false
	}
	major, _ := strconv.ParseFloat(match[1], 64)
	minor, _ := strconv.ParseFloat(match[2], 64)
	patch, _ := strconv.ParseFloat(match[3], 64)
	return semver{major, minor, patch, match[4]}, true
}

// ExtractVersion parses the first semver token from a plexer --version response.
func ExtractVersion(output string) *string {
	match := versionTokenPattern.FindStringSubmatch(strings.TrimSpace(output))
	if match == nil {
		return nil
	}
	return &match[1]
}

// CompareVersions compares numeric semver values and intentionally ignores build metadata.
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
			if pair[0] < pair[1] {
				return -1, nil
			}
			return 1, nil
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
		xn, ex := strconv.ParseFloat(x, 64)
		yn, ey := strconv.ParseFloat(y, 64)
		numericX := ex == nil && regexp.MustCompile(`^\d+$`).MatchString(x)
		numericY := ey == nil && regexp.MustCompile(`^\d+$`).MatchString(y)
		if numericX && numericY {
			if xn < yn {
				return -1, nil
			}
			if xn > yn {
				return 1, nil
			}
			continue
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
	for _, term := range strings.Fields(strings.TrimSpace(value)) {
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
