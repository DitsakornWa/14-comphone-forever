package mdns

import (
	"fmt"
	"net"

	"github.com/hashicorp/mdns"
)

const Hostname = "comphone.local"

// Advertiser publishes comphone.local on the LAN via mDNS.
type Advertiser struct {
	srv *mdns.Server
}

// Start announces comphone.local → ip on the local network.
func Start(ip net.IP, port int) (*Advertiser, error) {
	if ip == nil || ip.To4() == nil {
		return nil, fmt.Errorf("need ipv4")
	}
	if port <= 0 {
		port = 8765
	}
	zone, err := mdns.NewMDNSService(
		"ComPhone",
		"_http._tcp.",
		"local.",
		Hostname+".",
		port,
		[]net.IP{ip.To4()},
		nil,
	)
	if err != nil {
		return nil, err
	}
	srv, err := mdns.NewServer(&mdns.Config{Zone: zone})
	if err != nil {
		return nil, err
	}
	return &Advertiser{srv: srv}, nil
}

func (a *Advertiser) Stop() {
	if a != nil && a.srv != nil {
		a.srv.Shutdown()
		a.srv = nil
	}
}
