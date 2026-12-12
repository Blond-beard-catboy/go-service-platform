package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateGeneratesService(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "notifications")

	if err := Create(Options{
		Name:      "notifications",
		Module:    "example.com/acme/notifications",
		OutputDir: output,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	required := []string{
		"go.mod",
		"go.sum",
		"cmd/api/main.go",
		"internal/httpapi/handler.go",
		"internal/postgres/store.go",
		"Dockerfile",
		"compose.yaml",
		".github/workflows/ci.yml",
		"deploy/kubernetes/kustomization.yaml",
		"deploy/observability/prometheus.yml",
		"deploy/observability/alloy-compose.alloy",
		"deploy/loki/loki.yml",
		"deploy/grafana/provisioning/datasources/prometheus.yml",
		"deploy/grafana/dashboards/service-overview.json",
		"deploy/kubernetes/logging.yaml",
		"scripts/smoke-test.sh",
	}
	for _, name := range required {
		if _, err := os.Stat(filepath.Join(output, name)); err != nil {
			t.Errorf("generated file %s: %v", name, err)
		}
	}

	goMod, err := os.ReadFile(filepath.Join(output, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goMod), "module example.com/acme/notifications") {
		t.Fatalf("go.mod does not contain requested module path: %s", goMod)
	}

	deployment, err := os.ReadFile(filepath.Join(output, "deploy/kubernetes/api.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(deployment), "name: notifications") {
		t.Fatalf("Kubernetes manifest does not contain rendered service name: %s", deployment)
	}

	info, err := os.Stat(filepath.Join(output, "scripts/smoke-test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Fatal("smoke-test.sh is not executable")
	}
}

func TestCreateRejectsUnsafeNames(t *testing.T) {
	for _, name := range []string{"", "../escape", "Notifications", "bad_name", "has space", "-prefix", "suffix-"} {
		t.Run(name, func(t *testing.T) {
			err := Create(Options{
				Name:      name,
				Module:    "example.com/acme/service",
				OutputDir: filepath.Join(t.TempDir(), "output"),
			})
			if err == nil {
				t.Fatalf("Create(%q) succeeded, want validation error", name)
			}
		})
	}
}

func TestCreateDoesNotOverwriteExistingFiles(t *testing.T) {
	output := t.TempDir()
	sentinel := filepath.Join(output, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Create(Options{
		Name:      "notifications",
		Module:    "example.com/acme/notifications",
		OutputDir: output,
	})
	if err == nil {
		t.Fatal("Create() succeeded for a non-empty directory")
	}
	content, readErr := os.ReadFile(sentinel)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(content) != "keep" {
		t.Fatalf("existing file changed: %q", content)
	}
}

func TestCreateRejectsInvalidModulePath(t *testing.T) {
	for _, module := range []string{"", "../escape", "not a module", "/absolute/path", "example.com/../bad"} {
		err := Create(Options{
			Name:      "notifications",
			Module:    module,
			OutputDir: filepath.Join(t.TempDir(), "output"),
		})
		if err == nil {
			t.Errorf("Create() accepted invalid module path %q", module)
		}
	}
}
