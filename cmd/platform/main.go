package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/blond-beard-catboy/go-service-platform/internal/scaffold"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "platform version %s\n", version)
		return nil
	case "create":
		return runCreate(args[1:], stdout, stderr)
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runCreate(args []string, stdout, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "service" {
		return errors.New("usage: platform create service <name> [--module <go-module>] [--output-dir <path>]")
	}

	name := strings.TrimSpace(args[1])
	flags := flag.NewFlagSet("create service", flag.ContinueOnError)
	flags.SetOutput(stderr)
	module := flags.String("module", "github.com/your-org/"+name, "Go module path for the generated service")
	outputDir := flags.String("output-dir", "./"+name, "directory where the service will be generated")
	if err := flags.Parse(args[2:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	if err := scaffold.Create(scaffold.Options{
		Name:      name,
		Module:    *module,
		OutputDir: *outputDir,
	}); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Created Go service %q in %s\n", name, *outputDir)
	fmt.Fprintf(stdout, "Next steps:\n  cd %s\n  cp .env.example .env\n  docker compose up --build -d\n  make test\n", *outputDir)
	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `Go Service Platform

Usage:
  platform version
  platform create service <name> [--module <go-module>] [--output-dir <path>]

Examples:
  platform create service notifications
  platform create service billing --module github.com/acme/billing --output-dir ./services/billing

The generated service includes Go HTTP API, PostgreSQL, JSON logs, Prometheus metrics,
Docker Compose, Kubernetes manifests, Grafana dashboard provisioning and GitHub Actions.`)
}
