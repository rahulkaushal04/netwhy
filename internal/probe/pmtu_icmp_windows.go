package probe

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/netip"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Windows has no unprivileged ICMP sockets; IcmpSendEcho is its ping API and
// needs no administrator rights.
var (
	iphlpapi        = syscall.NewLazyDLL("iphlpapi.dll")
	procCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
)

const ipFlagDF = 0x2 // IP_FLAG_DF: set the don't-fragment bit

// ipOptionInformation is IP_OPTION_INFORMATION.
type ipOptionInformation struct {
	TTL, TOS, Flags, OptionsSize uint8
	OptionsData                  uintptr
}

type winEcho struct {
	handle uintptr
	dst    uint32 // IPv4 address in network byte order
}

func openEchoer(dst netip.Addr) (echoer, error) {
	h, _, err := procCreateFile.Call()
	if h == 0 || h == ^uintptr(0) {
		return nil, fmt.Errorf("IcmpCreateFile: %w", err)
	}
	ip := dst.As4()
	return &winEcho{handle: h, dst: binary.LittleEndian.Uint32(ip[:])}, nil
}

func (e *winEcho) Close() error {
	procCloseHandle.Call(e.handle)
	return nil
}

func (e *winEcho) ping(ctx context.Context, payload int) bool {
	wait := pingWait
	if d, ok := ctx.Deadline(); ok {
		wait = min(wait, time.Until(d))
	}
	if wait <= 0 {
		return false
	}

	data := make([]byte, max(payload, 1))
	opts := &ipOptionInformation{TTL: 128, Flags: ipFlagDF}
	// ICMP_ECHO_REPLY is at most 40 bytes; the API also wants room for the
	// echoed data, 8 more bytes and an IO_STATUS_BLOCK.
	reply := make([]byte, 40+len(data)+8+16)

	n, _, _ := syscall.SyscallN(procSendEcho.Addr(),
		e.handle, uintptr(e.dst),
		uintptr(unsafe.Pointer(&data[0])), uintptr(payload),
		uintptr(unsafe.Pointer(opts)),
		uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)),
		uintptr(wait/time.Millisecond))
	runtime.KeepAlive(data)
	runtime.KeepAlive(opts)
	runtime.KeepAlive(reply)

	// With DF set, a packet that does not fit returns 0 replies. A reply's
	// Status field (offset 4) is 0 for IP_SUCCESS.
	return n > 0 && binary.LittleEndian.Uint32(reply[4:8]) == 0
}
