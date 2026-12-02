package netutil

import (
	"fmt"
	"regexp"
	"strings"
)

const HostAlias = "comphone.local"

var joinCodeRe = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{4,6}$`)

// IsJoinCode reports whether s is a valid 6-character session code.
func IsJoinCode(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(s, "-", "")))
	return joinCodeRe.MatchString(s)
}

// NormalizeJoinCode uppercases and strips dashes.
func NormalizeJoinCode(s string) string {
	return strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(s, "-", "")))
}

// PathCode is the code as it appears in a link. Four characters are split so they are easy to type.
func PathCode(code string) string {
	code = NormalizeJoinCode(code)
	if len(code) == 4 {
		return code[:2] + "-" + code[2:]
	}
	return code
}

// FormatJoinURL builds a receive link. Port 80 is left out so the address is shorter.
func FormatJoinURL(host string, port int, code string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 8765
	}
	portPart := ""
	if port != 80 {
		portPart = fmt.Sprintf(":%d", port)
	}
	return fmt.Sprintf("http://%s%s/%s", host, portPart, PathCode(code))
}

// TypeableJoin is the address a person types. A plain http link drops the scheme. An https link keeps it.
func TypeableJoin(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "http://") {
		return strings.TrimPrefix(raw, "http://")
	}
	return raw
}
