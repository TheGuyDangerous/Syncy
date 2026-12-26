package main

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const runAsEngine = "SYNCY_TEST_RUN_AS_ENGINE"

func TestMain(m *testing.M) {
	if os.Getenv(runAsEngine) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func startEngine(t *testing.T, args ...string) (*exec.Cmd, io.WriteCloser) {
	t.Helper()
	args = append(args, "-data-dir", t.TempDir(), "-listen", "127.0.0.1:0", "-api", "127.0.0.1:0")
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), runAsEngine+"=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	log := bufio.NewReader(stderr)
	if line, err := log.ReadString('\n'); err != nil || !strings.Contains(line, "syncyd starting") {
		t.Fatalf("first line = %q, %v", line, err)
	}
	go func() { _, _ = io.Copy(io.Discard, log) }()
	return cmd, stdin
}

func waitFor(cmd *exec.Cmd) <-chan error {
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	return ended
}

func TestEngineStopsWithStdin(t *testing.T) {
	cmd, stdin := startEngine(t, "-stop-with-stdin")
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-waitFor(cmd):
		if err != nil {
			t.Fatalf("engine ended with %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("engine still runs")
	}
}

func TestEngineOutlivesStdinByDefault(t *testing.T) {
	cmd, stdin := startEngine(t)
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	ended := waitFor(cmd)
	select {
	case err := <-ended:
		t.Fatalf("engine ended with %v", err)
	case <-time.After(time.Second):
	}
	_ = cmd.Process.Kill()
	<-ended
}
