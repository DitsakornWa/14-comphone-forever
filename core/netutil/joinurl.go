package netutil

import (
	"fmt"
	"regexp"
	"strings"
)

const HostAlias = "comphone.local"

var joinCodeRe = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`)

// IsJoinCode reports whether s is a valid 6-character session code.
func IsJoinCode(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(s, "-", "")))
	return joinCodeRe.MatchString(s)
}

// NormalizeJoinCode uppercases and strips dashes.
func NormalizeJoinCode(s string) string {
	return strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(s, "-", "")))
}

// FormatJoinURL builds a one-link receive URL: http://host:port/CODE
func FormatJoinURL(host string, port int, code string) string {
	host = strings.TrimSpace(host)
	code = NormalizeJoinCode(code)
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 8765
	}
	return fmt.Sprintf("http://%s:%d/%s", host, port, code)
}
