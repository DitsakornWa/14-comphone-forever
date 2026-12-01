//go:build !windows

package netutil

// EnsureFirewallAllowTCP is a no-op on non-Windows.
func EnsureFirewallAllowTCP(port int, ruleName string) bool {
	return true
}

// FirewallHint is unused on non-Windows builds but kept for API parity.
func FirewallHint(port int) string {
	return ""
}
