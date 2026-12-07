package probe

import (
	"net"
	"slices"
	"testing"
)

func ipnet(cidr string) *net.IPNet {
	ip, n, _ := net.ParseCIDR(cidr)
	n.IP = ip
	return n
}

func TestUsableAddrs(t *testing.T) {
	tests := []struct {
		name  string
		flags net.Flags
		addrs []net.Addr
		want  []string
	}{
		{"private IPv4 counts", net.FlagUp, []net.Addr{ipnet("192.168.1.5/24")}, []string{"en0 192.168.1.5"}},
		{"global IPv6 counts", net.FlagUp, []net.Addr{ipnet("2001:db8::1/64")}, []string{"en0 2001:db8::1"}},
		{"DHCP failed: IPv4 link-local does not count", net.FlagUp, []net.Addr{ipnet("169.254.7.7/16")}, nil},
		{"IPv6 link-local does not count", net.FlagUp, []net.Addr{ipnet("fe80::1/64")}, nil},
		{"a down interface does not count", 0, []net.Addr{ipnet("192.168.1.5/24")}, nil},
		{"loopback does not count", net.FlagUp | net.FlagLoopback, []net.Addr{ipnet("127.0.0.1/8")}, nil},
		{"only the usable address is kept", net.FlagUp, []net.Addr{ipnet("fe80::1/64"), ipnet("10.0.0.2/24")}, []string{"en0 10.0.0.2"}},
	}
	for _, tc := range tests {
		if got := usableAddrs("en0", tc.flags, tc.addrs); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
