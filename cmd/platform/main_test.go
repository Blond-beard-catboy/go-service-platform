package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"version"}, &stdout, &stderr); err != nil {
		t.Fatalf("run version: %v", err)
	}
	if got, want := strings.TrimSpace(stdout.String()), "platform version "+version; got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"help"}, &stdout, &stderr); err != nil {
		t.Fatalf("run help: %v", err)
	}
	if !strings.Contains(stdout.String(), "platform create service") {
		t.Fatalf("help output does not contain create command: %s", stdout.String())
	}
}

func TestRunCreateService(t *testing.T) {
	output := filepath.Join(t.TempDir(), "catalog")
	var stdout, stderr bytes.Buffer
	err := run([]string{
		"create", "service", "catalog",
		"--module", "example.com/acme/catalog",
		"--output-dir", output,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run create service: %v; stderr=%s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Created Go service") {
		t.Fatalf("unexpected success output: %s", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(output, "cmd/api/main.go")); err != nil {
		t.Fatalf("generated API entrypoint: %v", err)
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"deploy"}, &stdout, &stderr); err == nil {
		t.Fatal("run accepted unknown command")
	}
}

func TestRunCreateRejectsMissingServiceName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"create", "service"}, &stdout, &stderr); err == nil {
		t.Fatal("run accepted missing service name")
	}
}
