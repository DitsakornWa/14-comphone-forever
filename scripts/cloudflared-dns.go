package main

import (
	"context"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// Android runs this binary outside the system resolver, and /etc/resolv.conf
// points at [::1]:53, which refuses the lookup. COMPHONE_DNS is the phone's
// own DNS list. Loopback addresses are never used.
func init() {
	servers := dnsTargets(os.Getenv("COMPHONE_DNS"))
	var n atomic.Uint32
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			target := servers[int(n.Add(1)-1)%len(servers)]
			dialNet := "udp"
			if strings.HasPrefix(network, "tcp") {
				dialNet = "tcp"
			}
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, dialNet, target)
		},
	}
}

func dnsTargets(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if ip := net.ParseIP(part); ip != nil {
			if ip.IsLoopback() {
				continue
			}
			part = net.JoinHostPort(ip.String(), "53")
		} else if !strings.Contains(part, ":") {
			part += ":53"
		}
		out = append(out, part)
	}
	if len(out) == 0 {
		return []string{"8.8.8.8:53", "1.1.1.1:53"}
	}
	return out
}
