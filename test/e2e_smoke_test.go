//go:build e2e

package test_test

import (
	"strings"
	"testing"
	"time"
)

func TestGomionBinary_StartsAndRenders(t *testing.T) {
	binPath := buildGomion(t)

	g := spawnGomion(t, binPath, 120, 40, "commit")
	defer g.close()

	// Wait for the app to render something on screen.
	// With the VT emulator properly wired, Bubble Tea's terminal queries
	// get answered, so the app should fully initialize and render its UI.
	time.Sleep(3 * time.Second)

	screen := g.screen()
	t.Logf("Screen after startup (%d chars):\n%s", len(screen), screen)

	if strings.TrimSpace(screen) == "" {
		t.Fatal("expected non-empty screen content after startup")
	}
}

func TestGomionBinary_QuitWithQ(t *testing.T) {
	binPath := buildGomion(t)

	g := spawnGomion(t, binPath, 120, 40, "commit")

	// Wait for initial render
	time.Sleep(3 * time.Second)

	screen := g.screen()
	if strings.TrimSpace(screen) == "" {
		t.Fatal("expected non-empty screen before quit")
	}

	// Send 'q' to quit
	g.sendKeys("q")
	time.Sleep(1 * time.Second)

	// Clean up — process should have exited
	if g.cmd.Process != nil {
		g.cmd.Process.Kill()
	}
	g.term.Close()
	g.pty.Close()
}
