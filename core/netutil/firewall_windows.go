//go:build windows

package netutil

import (
	"fmt"
	"os/exec"
	"strconv"
)

// EnsureFirewallAllowTCP tries to allow inbound TCP on port (Windows).
// Returns true if the rule was added/updated; false if skipped or failed (often needs admin once).
func EnsureFirewallAllowTCP(port int, ruleName string) bool {
	if ruleName == "" {
		ruleName = "ComPhone"
	}
	portStr := strconv.Itoa(port)
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+ruleName).Run()
	cmd := exec.Command(
		"netsh", "advfirewall", "firewall", "add", "rule",
		"name="+ruleName,
		"dir=in",
		"action=allow",
		"protocol=TCP",
		"localport="+portStr,
		"profile=any",
		"enable=yes",
	)
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// FirewallHint returns operator text when the firewall rule could not be added.
func FirewallHint(port int) string {
	return fmt.Sprintf(
		"If the phone cannot open the page: allow TCP port %d in Windows Firewall (run as Admin once): netsh advfirewall firewall add rule name=ComPhone dir=in action=allow protocol=TCP localport=%d profile=any",
		port, port,
	)
}
