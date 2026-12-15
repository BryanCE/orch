package pty

import "sort"

func ptyEnvironment(values map[string]*string) []string {
	out := make([]string, 0, len(values))
	for key, value := range values {
		if value != nil {
			out = append(out, key+"="+*value)
		}
	}
	sort.Strings(out)
	return out
}
