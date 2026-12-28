//go:build linux

package domains

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

func captureModeName() string {
	return "Linux packet capture (DNS answers, TLS SNI, HTTP Host)"
}

// runCapture opens an AF_PACKET raw socket on all interfaces and inspects
// captured frames. It requires root or CAP_NET_RAW. Domain extraction is done
// in userspace from DNS answers and the first client payload of TCP flows.
func runCapture(ctx context.Context, emit func(Observation)) error {
	protocol := htons(unix.ETH_P_ALL)
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC, int(protocol))
	if err != nil {
		if errors.Is(err, unix.EPERM) || errors.Is(err, unix.EACCES) {
			return fmt.Errorf("packet capture requires root or CAP_NET_RAW: %w", err)
		}
		return fmt.Errorf("open packet capture socket: %w", err)
	}
	defer unix.Close(fd)

	if err := unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: protocol, Ifindex: 0}); err != nil {
		return fmt.Errorf("bind packet capture socket: %w", err)
	}
	tv := unix.NsecToTimeval(int64(300 * time.Millisecond))
	_ = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)

	inspector := NewPacketInspector()
	buf := make([]byte, 65536)
	for {
		if ctx.Err() != nil {
			return nil
		}
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err != nil {
			if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EINTR) {
				continue
			}
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("read packet capture socket: %w", err)
		}
		if n <= 0 {
			continue
		}
		inspector.InspectFrame(buf[:n], emit)
	}
}

func htons(v uint16) uint16 {
	return v<<8&0xff00 | v>>8
}
