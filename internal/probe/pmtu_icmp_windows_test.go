package probe

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

func TestWindowsEchoToLoopback(t *testing.T) {
	e, err := openEchoer(netip.MustParseAddr("127.0.0.1"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, size := range []int{0, 56, 1472} {
		if !e.ping(ctx, size) {
			t.Errorf("no reply for a %d byte payload", size)
		}
	}
}
