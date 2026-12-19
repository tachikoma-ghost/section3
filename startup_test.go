package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A daemon that cannot start must say why on stderr, not only in its log file:
// as a container entrypoint nobody reads the log (halo clients, 2026-12-19).
func TestStartupFailureIsPrintedToStderr(t *testing.T) {
	if os.Getenv("SECTION3_STARTUP_CHILD") == "1" {
		configDir = os.Getenv("SECTION3_TEST_CONF")
		logDir = os.Getenv("SECTION3_TEST_LOGS")
		socketPath = os.Getenv("SECTION3_TEST_SOCK")
		runDaemon()
		return
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "conf.d")
	if err := os.Mkdir(conf, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestStartupFailureIsPrintedToStderr$")
	cmd.Env = append(os.Environ(),
		"SECTION3_STARTUP_CHILD=1",
		"SECTION3_TEST_CONF="+conf,
		"SECTION3_TEST_LOGS="+filepath.Join(dir, "logs"),
		"SECTION3_TEST_SOCK="+filepath.Join(dir, "s.sock"),
	)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("daemon with an empty config directory exited 0")
	}
	if !strings.Contains(stderr.String(), "no config files in "+conf) {
		t.Fatalf("stderr does not name the startup failure:\n%s", stderr.String())
	}
}
