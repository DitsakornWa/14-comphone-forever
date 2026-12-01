package netutil

import (
	"os/exec"
	"strings"
)

// CurrentSSID returns the connected Wi-Fi name, or empty when it cannot be read.
func CurrentSSID() string {
	out, err := exec.Command("netsh", "wlan", "show", "interfaces").Output()
	if err != nil {
		return ""
	}
	return ParseSSID(string(out))
}

// ParseSSID reads the connected SSID from `netsh wlan show interfaces` text.
// BSSID lines are ignored.
func ParseSSID(text string) string {
	for _, line := range strings.Split(text, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(parts[0]), "SSID") {
			return strings.TrimSpace(parts[1])
		}
	}
	return ""
}
