package anytype

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const helperBin = "/opt/Anytype/resources/app.asar.unpacked/dist/anytypeHelper"

// StatusMsg carries a human-readable status string for the TUI status bar.
type StatusMsg struct{ Text string }

// EnsureRunning finds the gRPC address of a running anytypeHelper, or starts one.
// It returns the native gRPC address (not the gRPC-Web proxy address) to connect to.
// binPath overrides the default helper binary path when non-empty.
// dispatch may be nil when running outside a TUI.
func EnsureRunning(ctx context.Context, _, binPath string, dispatch func(tea.Msg)) (string, error) {
	emit := func(text string) {
		if dispatch != nil {
			dispatch(StatusMsg{Text: text})
		}
	}

	// If anytypeHelper is already running (e.g. Anytype desktop), discover its gRPC port.
	if pid, ok := findHelperPID(); ok {
		if addr, err := discoverGRPCAddr(pid); err == nil {
			return addr, nil
		}
	}

	if binPath == "" {
		binPath = helperBin
	}

	emit("starting anytypeHelper…")
	// Pass two zero-address args: native gRPC addr and gRPC-Web proxy addr.
	cmd := exec.CommandContext(ctx, binPath, "127.0.0.1:0", "127.0.0.1:0")
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start anytypeHelper: %w", err)
	}
	pid := cmd.Process.Pid

	const maxDelay = 5 * time.Second
	delay := 100 * time.Millisecond

	for {
		select {
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			return "", ctx.Err()
		case <-time.After(delay):
		}

		if addr, err := discoverGRPCAddr(pid); err == nil {
			return addr, nil
		}

		delay *= 2
		if delay > maxDelay {
			delay = maxDelay
		}
		emit(fmt.Sprintf("waiting for daemon…"))
	}
}

// findHelperPID returns the PID of a running anytypeHelper process, if any.
func findHelperPID() (int, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(comm)) == "anytypeHelper" {
			return pid, true
		}
	}
	return 0, false
}

// discoverGRPCAddr finds the native gRPC (HTTP/2) listening port of the given process.
func discoverGRPCAddr(pid int) (string, error) {
	// Collect socket inodes open by this process.
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return "", fmt.Errorf("read fd dir: %w", err)
	}
	inodes := make(map[string]bool)
	for _, e := range entries {
		target, err := os.Readlink(fmt.Sprintf("%s/%s", fdDir, e.Name()))
		if err != nil {
			continue
		}
		if strings.HasPrefix(target, "socket:[") && strings.HasSuffix(target, "]") {
			inodes[target[8:len(target)-1]] = true
		}
	}

	// Read the process's TCP table and find LISTEN entries matching its inodes.
	tcpData, err := os.ReadFile(fmt.Sprintf("/proc/%d/net/tcp", pid))
	if err != nil {
		return "", fmt.Errorf("read net/tcp: %w", err)
	}
	var addrs []string
	for _, line := range strings.Split(string(tcpData), "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		if fields[3] != "0A" { // 0A = TCP_LISTEN
			continue
		}
		if !inodes[fields[9]] {
			continue
		}
		if addr := hexToTCPAddr(fields[1]); addr != "" {
			addrs = append(addrs, addr)
		}
	}

	for _, addr := range addrs {
		if isHTTP2(addr) {
			return addr, nil
		}
	}
	return "", fmt.Errorf("no gRPC port found for pid %d (checked: %v)", pid, addrs)
}

// hexToTCPAddr converts a /proc/net/tcp local_address field to "host:port".
// The IP is stored little-endian hex and the port big-endian hex.
func hexToTCPAddr(s string) string {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return ""
	}
	ipInt, err := strconv.ParseUint(parts[0], 16, 32)
	if err != nil {
		return ""
	}
	port, err := strconv.ParseUint(parts[1], 16, 16)
	if err != nil {
		return ""
	}
	ip := fmt.Sprintf("%d.%d.%d.%d",
		byte(ipInt), byte(ipInt>>8), byte(ipInt>>16), byte(ipInt>>24))
	return fmt.Sprintf("%s:%d", ip, port)
}

// isHTTP2 returns true if the addr speaks HTTP/2 (i.e. is a native gRPC server).
func isHTTP2(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(500 * time.Millisecond)) //nolint:errcheck
	// Send the HTTP/2 client connection preface.
	if _, err := io.WriteString(conn, "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"); err != nil {
		return false
	}
	// Read the frame header: [length(3)] [type(1)] [flags(1)] [stream_id(4)]
	// SETTINGS frame type = 0x04.
	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return false
	}
	return hdr[3] == 0x04
}

// ProbePort returns true if a TCP listener is accepting connections on addr.
func ProbePort(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
