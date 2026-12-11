package apigen

import (
	"strings"
	"unicode"
)

// pascal turns a JSON name or value into an exported Go identifier, with Go's initialisms in
// capitals: "spawn-headless" is SpawnHeadless, "orch_dir" is OrchDir, "sessionId" is SessionID,
// "INVALID_PARAMS" is InvalidParams.
func pascal(text string) string {
	words := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out strings.Builder
	for _, word := range words {
		if strings.ToUpper(word) == word {
			word = strings.ToLower(word)
		}
		for _, part := range camelParts(word) {
			out.WriteString(exported(part))
		}
	}
	name := out.String()
	if name == "" {
		return "Empty"
	}
	if unicode.IsDigit(rune(name[0])) {
		return "N" + name
	}
	return name
}

// camelParts splits a camelCase word where a capital follows a lower-case letter or a digit:
// "sessionId" is session, Id.
func camelParts(word string) []string {
	runes := []rune(word)
	parts := []string{}
	start := 0
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) && !unicode.IsUpper(runes[i-1]) {
			parts = append(parts, string(runes[start:i]))
			start = i
		}
	}
	return append(parts, string(runes[start:]))
}

// exported is one word of an identifier: an initialism in capitals, any other word capitalised.
func exported(part string) string {
	if upper := strings.ToUpper(part); initialisms[upper] {
		return upper
	}
	runes := []rune(part)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// initialisms are the words Go writes in capitals (golint's list).
var initialisms = map[string]bool{
	"ACL": true, "API": true, "ASCII": true, "CPU": true, "CSS": true, "DNS": true, "EOF": true,
	"GUID": true, "HTML": true, "HTTP": true, "HTTPS": true, "ID": true, "IP": true, "JSON": true,
	"LHS": true, "QPS": true, "RAM": true, "RHS": true, "RPC": true, "SLA": true, "SMTP": true,
	"SQL": true, "SSH": true, "TCP": true, "TLS": true, "TTL": true, "UDP": true, "UI": true,
	"UID": true, "UUID": true, "URI": true, "URL": true, "UTF8": true, "VM": true, "XML": true,
	"XMPP": true, "XSRF": true, "XSS": true,
}
