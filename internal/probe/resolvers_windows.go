package probe

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

const ifTypeSoftwareLoopback = 24

// siteLocal is the fec0::/10 range. Windows lists three of these as
// placeholder IPv6 resolvers on adapters that have none; nothing answers there.
var siteLocal = netip.MustParsePrefix("fec0::/10")

// discoverResolvers returns the DNS servers of every adapter that is up.
func discoverResolvers() ([]string, error) {
	var aa *windows.IpAdapterAddresses
	size := uint32(15 << 10)
	for range 3 {
		buf := make([]byte, size)
		aa = (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST, 0, aa, &size)
		if err == nil {
			break
		}
		aa = nil
		if err != windows.ERROR_BUFFER_OVERFLOW {
			return nil, err
		}
	}
	if aa == nil {
		return nil, errors.New("could not read the adapter list")
	}

	seen := map[string]bool{}
	var out []string
	for a := aa; a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp || a.IfType == ifTypeSoftwareLoopback {
			continue
		}
		for d := a.FirstDnsServerAddress; d != nil; d = d.Next {
			ip, ok := netip.AddrFromSlice(d.Address.IP())
			if !ok || siteLocal.Contains(ip) {
				continue
			}
			ip = ip.Unmap()
			if ip.Is6() && ip.IsLinkLocalUnicast() {
				ip = ip.WithZone(strconv.FormatUint(uint64(a.Ipv6IfIndex), 10))
			}
			if s := net.JoinHostPort(ip.String(), "53"); !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no DNS server is configured on an active adapter")
	}
	return out, nil
}
