//go:build e2e

package test_test

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/vt"
	"github.com/charmbracelet/x/xpty"
)

// buildGomion compiles the gomion binary to a temp directory and returns its path.
func buildGomion(t *testing.T) string {
	t.Helper()

	binPath := t.TempDir() + "/gomion"
	cmd := exec.Command("go", "build", "-o", binPath, "../cmd/gomion")
	cmd.Env = append(cmd.Environ(), "GOEXPERIMENT=jsonv2")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	return binPath
}

// gomionPTY holds the PTY and VT emulator for an E2E test session.
// The VT emulator is bidirectionally wired to the PTY:
//   - PTY output → emulator.Write() (renders screen)
//   - emulator.Read() → PTY input (sends query responses back)
type gomionPTY struct {
	pty  xpty.Pty
	term *vt.Emulator
	cmd  *exec.Cmd
	mu   sync.Mutex
}

// spawnGomion starts the gomion binary in a PTY with VT emulator.
// The emulator is bidirectionally wired so terminal queries get answered.
func spawnGomion(t *testing.T, binPath string, cols, rows int, args ...string) *gomionPTY {
	t.Helper()

	pty, err := xpty.NewPty(cols, rows)
	if err != nil {
		t.Fatalf("failed to create PTY: %v", err)
	}

	cmdArgs := append([]string{}, args...)
	cmd := exec.Command(binPath, cmdArgs...)
	cmd.Env = append(cmd.Environ(),
		"TERM=xterm-256color",
		"GOEXPERIMENT=jsonv2",
	)

	err = pty.Start(cmd)
	if err != nil {
		pty.Close()
		t.Fatalf("failed to start gomion: %v", err)
	}

	term := vt.NewEmulator(cols, rows)

	g := &gomionPTY{
		pty:  pty,
		term: term,
		cmd:  cmd,
	}

	// Goroutine 1: PTY output → VT emulator
	// Reads what the process writes and feeds it to the emulator for rendering.
	go func() {
		buf := make([]byte, 4096)
		for {
			n, readErr := pty.Read(buf)
			if readErr != nil {
				return
			}
			g.mu.Lock()
			term.Write(buf[:n])
			g.mu.Unlock()
		}
	}()

	// Goroutine 2: VT emulator responses → PTY input
	// Reads terminal query responses from the emulator and sends them back
	// to the process via the PTY. Without this, Bubble Tea's capability
	// queries block forever.
	go func() {
		buf := make([]byte, 1024)
		for {
			n, readErr := term.Read(buf)
			if readErr != nil {
				return
			}
			pty.Write(buf[:n])
		}
	}()

	return g
}

// screen returns the current VT emulator screen as plain text.
func (g *gomionPTY) screen() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.term.String()
}

// render returns the current VT emulator screen with ANSI styling.
func (g *gomionPTY) render() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.term.Render()
}

// sendKeys writes raw key bytes to the PTY.
func (g *gomionPTY) sendKeys(keys ...string) {
	for _, k := range keys {
		g.pty.Write([]byte(k))
	}
}

// close cleans up the PTY, emulator, and process.
func (g *gomionPTY) close() {
	g.sendKeys(keyCtrlC)
	// Give process a moment to exit gracefully
	time.Sleep(200 * time.Millisecond)
	if g.cmd.Process != nil {
		g.cmd.Process.Kill()
	}
	g.term.Close()
	g.pty.Close()
}

// waitForScreen polls the VT emulator until the screen contains the expected
// text or the timeout expires.
func waitForScreen(t *testing.T, g *gomionPTY, text string, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(g.screen(), text) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %q in screen:\n%s", text, g.screen())
}

// waitForScreenAbsent polls until the screen does NOT contain the text,
// or the timeout expires.
func waitForScreenAbsent(t *testing.T, g *gomionPTY, text string, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !strings.Contains(g.screen(), text) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %q to disappear from screen:\n%s", text, g.screen())
}

// Common key escape sequences
const (
	keyEnter    = "\r"
	keyEscape   = "\x1b"
	keyTab      = "\t"
	keyUp       = "\x1b[A"
	keyDown     = "\x1b[B"
	keyRight    = "\x1b[C"
	keyLeft     = "\x1b[D"
	keyCtrlC    = "\x03"
	keyShiftTab = "\x1b[Z"
)
