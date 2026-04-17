package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestRunPrintsGreeting(t *testing.T) {
	stdout, restore := captureStdout(t)

	if code := run(nil); code != 0 {
		restore()
		t.Fatalf("run(nil) exit code = %d, want 0", code)
	}

	restore()

	if got := stdout.String(); got != "gpy-test says hello\n" {
		t.Fatalf("run(nil) output = %q, want %q", got, "gpy-test says hello\n")
	}
}

func TestRunVersionFlag(t *testing.T) {
	stdout, restore := captureStdout(t)

	if code := run([]string{"--version"}); code != 0 {
		restore()
		t.Fatalf("run(--version) exit code = %d, want 0", code)
	}

	restore()

	if got := stdout.String(); got != Version+"\n" {
		t.Fatalf("run(--version) output = %q, want %q", got, Version+"\n")
	}
}

func captureStdout(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()

	originalStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}

	os.Stdout = w
	buffer := &bytes.Buffer{}
	done := make(chan struct{})

	go func() {
		_, _ = io.Copy(buffer, r)
		close(done)
	}()

	return buffer, func() {
		_ = w.Close()
		os.Stdout = originalStdout
		<-done
		_ = r.Close()
	}
}
