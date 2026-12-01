package netutil

import (
	"net"
	"sort"
	"strings"
)

// AddrInfo is a candidate join address with ranking metadata.
type AddrInfo struct {
	IP    string
	Iface string
	Score int
}

// LANAddresses returns non-loopback IPv4 addresses likely usable for join URLs.
func LANAddresses() []string {
	infos := RankedAddresses()
	out := make([]string, 0, len(infos))
	for _, a := range infos {
		out = append(out, a.IP)
	}
	return out
}

// RankedAddresses lists usable IPv4s, best first (hotspot / Wi‑Fi preferred; virtual NICs dropped).
func RankedAddresses() []AddrInfo {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []AddrInfo
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := iface.Name
		if isVirtualIface(name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() || ip.To4() == nil {
				continue
			}
			s := ip.String()
			if strings.HasPrefix(s, "169.254.") {
				continue
			}
			out = append(out, AddrInfo{
				IP:    s,
				Iface: name,
				Score: scoreAddr(s, name),
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].IP < out[j].IP
	})
	return out
}

func isVirtualIface(name string) bool {
	n := strings.ToLower(name)
	needles := []string{
		"vethernet", "virtualbox", "vmware", "hyper-v", "docker", "wsl",
		"npcap", "loopback", "bluetooth", "isatap", "teredo", "vpn",
	}
	for _, x := range needles {
		if strings.Contains(n, x) {
			return true
		}
	}
	return false
}

func scoreAddr(ip, iface string) int {
	score := 0
	n := strings.ToLower(iface)
	switch {
	case strings.HasPrefix(ip, "192.168.43."): // Android hotspot client
		score += 200
	case strings.HasPrefix(ip, "192.168.137."): // Windows Mobile Hotspot client/host LAN
		score += 190
	case strings.HasPrefix(ip, "192.168."):
		score += 80
	case strings.HasPrefix(ip, "10."):
		score += 40
	case strings.HasPrefix(ip, "172."):
		score += 30
	}
	if strings.Contains(n, "wi-fi") || strings.Contains(n, "wifi") || strings.Contains(n, "wlan") {
		score += 50
	}
	if strings.Contains(n, "local area connection") || strings.Contains(n, "mobile") {
		score += 40
	}
	if strings.Contains(n, "ethernet") {
		score += 20
	}
	return score
}

// LooksPublicOrGuest is a heuristic for warning the user (network warn B).
func LooksPublicOrGuest(ssidHint string) bool {
	s := strings.ToLower(strings.TrimSpace(ssidHint))
	if s == "" {
		return false
	}
	needles := []string{"guest", "public", "free wifi", "freewifi", "airport", "hotel", "cafe", "starbucks"}
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

// LooksLockedCampus detects campus / eduroam-style SSIDs where client isolation is common.
func LooksLockedCampus(ssidHint string) bool {
	s := strings.ToLower(strings.TrimSpace(ssidHint))
	if s == "" {
		return false
	}
	needles := []string{"chula", "chulawifi", "eduroam", "university", "campus", "cuwifi", "cu-wifi"}
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

// PreferJoinIP picks the best ranked address.
func PreferJoinIP(addrs []string) string {
	if len(addrs) == 0 {
		ranked := RankedAddresses()
		if len(ranked) > 0 {
			return ranked[0].IP
		}
		return "127.0.0.1"
	}
	// Re-score given list against live iface names when possible.
	ranked := RankedAddresses()
	best := map[string]int{}
	for _, r := range ranked {
		best[r.IP] = r.Score
	}
	pick := addrs[0]
	pickScore := -1
	for _, a := range addrs {
		s := best[a]
		if s == 0 {
			s = scoreAddr(a, "")
		}
		if s > pickScore {
			pickScore = s
			pick = a
		}
	}
	return pick
}

// LooksLikePhoneHotspotClient is true when this machine is on a typical phone-hotspot subnet.
func LooksLikePhoneHotspotClient() bool {
	for _, a := range RankedAddresses() {
		if strings.HasPrefix(a.IP, "192.168.43.") || strings.HasPrefix(a.IP, "192.168.137.") {
			return true
		}
	}
	return false
}
