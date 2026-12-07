package probe

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestGatewayResult(t *testing.T) {
	gw := netip.MustParseAddr("192.168.1.1")
	tests := []struct {
		state string
		want  Status
	}{
		{"reachable", Pass},
		{"stale", Pass},
		{"delay", Pass},
		{"probe", Pass},
		{"permanent", Pass},
		{"present", Pass},
		{"failed", Fail},
		{"incomplete", Fail},
		{"none", Fail},
		{"", Fail},
	}
	for _, tc := range tests {
		if got, _ := gatewayResult(gw, "eth0", tc.state, "aa:bb:cc:dd:ee:ff"); got != tc.want {
			t.Errorf("state %q: status = %s, want %s", tc.state, got, tc.want)
		}
	}
}

func runGateway(t *testing.T, p Gateway) Result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p.poke = func(netip.Addr) {} // a test must not send packets
	return p.Run(ctx)
}

func foundGateway(context.Context) (netip.Addr, string, error) {
	return netip.MustParseAddr("192.0.2.1"), "eth0", nil
}

func TestGatewayWithoutNextHop(t *testing.T) {
	got := runGateway(t, Gateway{find: func(context.Context) (netip.Addr, string, error) {
		return netip.Addr{}, "", errNoGateway
	}})
	if got.Status != Pass || !strings.Contains(got.Summary, "directly connected") {
		t.Errorf("got %s %q, want pass: a VPN link has no gateway to check", got.Status, got.Summary)
	}
}

func TestGatewayUnsupportedOS(t *testing.T) {
	got := runGateway(t, Gateway{find: func(context.Context) (netip.Addr, string, error) {
		return netip.Addr{}, "", errUnsupported
	}})
	if got.Status != Pass || !strings.Contains(got.Summary, "only available on Linux") {
		t.Errorf("got %s %q, want a pass that says the check was skipped", got.Status, got.Summary)
	}
}

func TestGatewayNotFoundWarns(t *testing.T) {
	got := runGateway(t, Gateway{find: func(context.Context) (netip.Addr, string, error) {
		return netip.Addr{}, "", errors.New("netlink: operation not permitted")
	}})
	if got.Status != Warn {
		t.Errorf("status = %s, want warn: failing to look is not evidence of a broken router", got.Status)
	}
}

func TestGatewayARPResolvesLate(t *testing.T) {
	states := []string{"incomplete", "incomplete", "reachable"}
	calls := 0
	got := runGateway(t, Gateway{find: foundGateway, lookup: func(context.Context, netip.Addr, string) (string, string, error) {
		s := states[min(calls, len(states)-1)]
		calls++
		return s, "aa:bb:cc:dd:ee:ff", nil
	}})
	if got.Status != Pass || calls != 3 {
		t.Errorf("got %s after %d lookups, want pass once ARP resolves", got.Status, calls)
	}
}

func TestGatewayThatNeverAnswersFails(t *testing.T) {
	got := runGateway(t, Gateway{find: foundGateway, lookup: func(context.Context, netip.Addr, string) (string, string, error) {
		return "incomplete", "", nil
	}})
	if got.Status != Fail || !strings.Contains(got.Summary, "did not answer ARP") {
		t.Errorf("got %s %q, want fail: did not answer ARP", got.Status, got.Summary)
	}
}

func TestGatewayUnreadableTableWarns(t *testing.T) {
	got := runGateway(t, Gateway{find: foundGateway, lookup: func(context.Context, netip.Addr, string) (string, string, error) {
		return "", "", errors.New("permission denied")
	}})
	if got.Status != Warn || !strings.Contains(got.Summary, "could not read the neighbour table") {
		t.Errorf("got %s %q, want warn, not a router failure", got.Status, got.Summary)
	}
}
