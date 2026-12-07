package probe

import (
	"net"
	"net/netip"
	"testing"
)

func TestDiscoverResolvers(t *testing.T) {
	got, err := discoverResolvers()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range got {
		host, _, err := net.SplitHostPort(r)
		if err != nil {
			t.Errorf("%q is not host:port: %v", r, err)
			continue
		}
		if ip, err := netip.ParseAddr(host); err != nil || siteLocal.Contains(ip) {
			t.Errorf("%q should be a usable address", r)
		}
	}
}
