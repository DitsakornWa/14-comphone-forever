package host

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/comphone/forever/core/mdns"
	"github.com/comphone/forever/core/netutil"
	"github.com/comphone/forever/core/server"
	"github.com/comphone/forever/core/session"
	"github.com/comphone/forever/core/tunnel"
	"github.com/comphone/forever/web"
)

// Host wraps session + HTTP for GUI apps.
type Host struct {
	mu         sync.Mutex
	mgr        *session.Manager
	srv        *http.Server
	listener   net.Listener
	port       int
	session    *session.Session
	stopTunnel func() error
	publicURL  string
	mdnsAdv    *mdns.Advertiser
}

func defaultOpenTunnel(port int) (string, func() error, error) {
	t, err := tunnel.StartQuick(port)
	if err != nil {
		return "", nil, err
	}
	return t.PublicURL(), t.Stop, nil
}

var (
	openQuickTunnel   = defaultOpenTunnel
	tunnelIsAvailable = tunnel.Available
	detectSSID        = netutil.CurrentSSID
)

// SetJoinHooks replaces tunnel startup and Wi-Fi name detection. Tests use this so a locked-campus session does not open a public tunnel.
func SetJoinHooks(available func() bool, open func(port int) (string, func() error, error), ssid func() string) {
	if available != nil {
		tunnelIsAvailable = available
	}
	if open != nil {
		openQuickTunnel = open
	}
	if ssid != nil {
		detectSSID = ssid
	}
}

// ResetJoinHooks restores the real tunnel and Wi-Fi name detection.
func ResetJoinHooks() {
	openQuickTunnel = defaultOpenTunnel
	tunnelIsAvailable = tunnel.Available
	detectSSID = netutil.CurrentSSID
}

type StartResult struct {
	JoinCode        string   `json:"joinCode"`
	SessionID       string   `json:"sessionId"`
	URLs            []string `json:"urls"`
	PrimaryURL      string   `json:"primaryUrl"`
	TypeableURL     string   `json:"typeableUrl"`
	PublicURL       string   `json:"publicUrl"`
	Port            int      `json:"port"`
	WarnPublic      bool     `json:"warnPublic"`
	WarnCampus      bool     `json:"warnCampus"`
	ExpiresAt       string   `json:"expiresAt"`
	FirewallOK      bool     `json:"firewallOk"`
	ReachabilityTip string   `json:"reachabilityTip"`
	TunnelAvailable bool     `json:"tunnelAvailable"`
	InstallWindows  string   `json:"installWindows"`
	InstallAndroid  string   `json:"installAndroid"`
}

func New() *Host {
	return &Host{mgr: session.NewManager()}
}

func (h *Host) Start(files []string, artifacts map[string]string, ssidHint string, port int, useInternetLink bool) (*StartResult, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.stopLocked()

	if port <= 0 {
		port = 8765
	}
	sess, err := h.mgr.Start(files, session.DefaultTTL, artifacts)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		ln, err = net.Listen("tcp4", "0.0.0.0:0")
		if err != nil {
			h.mgr.Stop()
			return nil, err
		}
		port = ln.Addr().(*net.TCPAddr).Port
	}
	fwOK := netutil.EnsureFirewallAllowTCP(port, "ComPhone")

	api := &server.Server{Mgr: h.mgr, StaticFS: web.ReceiveFS(), Port: port}
	h.srv = &http.Server{Handler: api.Handler()}
	h.listener = ln
	h.port = port
	h.session = sess

	go func() { _ = h.srv.Serve(ln) }()

	ranked := netutil.RankedAddresses()
	ip := "127.0.0.1"
	if len(ranked) > 0 {
		ip = ranked[0].IP
	}
	if adv, err := mdns.Start(net.ParseIP(ip), port); err == nil {
		h.mdnsAdv = adv
	}
	// Phones do not resolve comphone.local, especially on locked Wi-Fi where multicast is blocked.
	primary := netutil.FormatJoinURL(ip, port, sess.JoinCode)
	urls := []string{primary}
	if h.mdnsAdv != nil {
		alias := netutil.FormatJoinURL(mdns.Hostname, port, sess.JoinCode)
		if alias != primary {
			urls = append(urls, alias)
		}
	}
	for _, a := range ranked {
		u := netutil.FormatJoinURL(a.IP, port, sess.JoinCode)
		if u != primary {
			urls = append(urls, u)
		}
	}

	ssid := strings.TrimSpace(ssidHint)
	if ssid == "" {
		ssid = strings.TrimSpace(detectSSID())
	}
	campus := netutil.LooksLockedCampus(ssid)
	needTunnel := useInternetLink
	if needTunnel && !tunnelIsAvailable() {
		_ = h.stopLocked()
		return nil, fmt.Errorf("the phone cannot open a local address until Internet link is available. Install cloudflared, or clear Internet link for a network the phone has joined")
	}

	public := ""
	if needTunnel {
		base, stop, err := openQuickTunnel(port)
		if err != nil {
			_ = h.stopLocked()
			return nil, err
		}
		h.stopTunnel = stop
		h.publicURL = strings.TrimRight(base, "/")
		public = h.publicURL + "/" + netutil.PathCode(sess.JoinCode)
		primary = public
	}

	tip := buildReachabilityTip(fwOK, port, ranked, campus, needTunnel, public != "")
	baseLocal := fmt.Sprintf("http://%s:%d", ip, port)
	instWin, instAnd := "", ""
	if sess.HasArtifact("windows") {
		instWin = baseLocal + "/install/windows"
		if public != "" {
			instWin = h.publicURL + "/install/windows"
		}
	}
	if sess.HasArtifact("android") {
		instAnd = baseLocal + "/install/android"
		if public != "" {
			instAnd = h.publicURL + "/install/android"
		}
	}

	return &StartResult{
		JoinCode:        sess.JoinCode,
		SessionID:       sess.ID,
		URLs:            urls,
		PrimaryURL:      primary,
		TypeableURL:     netutil.TypeableJoin(primary),
		PublicURL:       public,
		Port:            port,
		WarnPublic:      netutil.LooksPublicOrGuest(ssidHint) && !campus,
		WarnCampus:      campus && !needTunnel,
		ExpiresAt:       sess.ExpiresAt.UTC().Format(time.RFC3339),
		FirewallOK:      fwOK,
		ReachabilityTip: tip,
		TunnelAvailable: tunnel.Available(),
		InstallWindows:  instWin,
		InstallAndroid:  instAnd,
	}, nil
}

func buildReachabilityTip(fwOK bool, port int, ranked []netutil.AddrInfo, campus, usedTunnel, hasPublic bool) string {
	var parts []string
	if campus && !usedTunnel {
		parts = append(parts,
			"Campus / locked Wi‑Fi (e.g. ChulaWiFi) often blocks phone↔PC directly. Enable “Internet link (campus Wi‑Fi)” so both sides connect through Cloudflare, or use a personal hotspot.",
		)
	}
	if usedTunnel && hasPublic {
		parts = append(parts,
			"Internet link is on: receiver opens the https://….trycloudflare.com URL (works on ChulaWiFi). Keep this PC online until transfer finishes.",
		)
	}
	if netutil.LooksLikePhoneHotspotClient() && !usedTunnel {
		parts = append(parts,
			"Phone hotspot tip: if the phone is the receiver, prefer Phone = sender, or use Internet link / PC hotspot.",
		)
	}
	if !fwOK && !usedTunnel {
		parts = append(parts, netutil.FirewallHint(port))
	}
	if len(ranked) > 1 && !usedTunnel {
		var alts []string
		for i, a := range ranked {
			if i == 0 {
				continue
			}
			if i > 3 {
				break
			}
			alts = append(alts, a.IP)
		}
		if len(alts) > 0 {
			parts = append(parts, "If the page fails, try another PC IP: "+strings.Join(alts, ", "))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (h *Host) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stopLocked()
}

func (h *Host) stopLocked() error {
	if h.mdnsAdv != nil {
		h.mdnsAdv.Stop()
		h.mdnsAdv = nil
	}
	if h.stopTunnel != nil {
		_ = h.stopTunnel()
		h.stopTunnel = nil
	}
	h.publicURL = ""
	h.mgr.Stop()
	h.session = nil
	if h.srv != nil {
		_ = h.srv.Close()
		h.srv = nil
	}
	h.listener = nil
	return nil
}

func (h *Host) Status() map[string]any {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.session == nil || h.session.Expired() {
		return map[string]any{"active": false}
	}
	out := map[string]any{
		"active":    true,
		"joinCode":  h.session.JoinCode,
		"fileCount": len(h.session.Files),
		"port":      h.port,
		"expiresAt": h.session.ExpiresAt.UTC().Format(time.RFC3339),
	}
	if h.publicURL != "" {
		out["publicUrl"] = h.publicURL
	}
	return out
}

func (h *Host) TunnelAvailable() bool {
	return tunnel.Available()
}
