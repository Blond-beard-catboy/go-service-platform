package scaffold

import (
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

//go:embed all:templates/go-service
var templateFiles embed.FS

var serviceNamePattern = regexp.MustCompile(`^[a-z](?:[a-z0-9-]*[a-z0-9])?$`)
var modulePathPattern = regexp.MustCompile(`^[a-zA-Z0-9.-]+(?:/[a-zA-Z0-9._-]+)+$`)

type Options struct {
	Name      string
	Module    string
	OutputDir string
}

type templateData struct {
	Name   string
	Module string
}

type renderedFile struct {
	path string
	data []byte
	mode os.FileMode
}

func Create(opts Options) error {
	opts.Name = strings.TrimSpace(opts.Name)
	opts.Module = strings.TrimSpace(opts.Module)
	opts.OutputDir = strings.TrimSpace(opts.OutputDir)

	if !serviceNamePattern.MatchString(opts.Name) || len(opts.Name) > 40 {
		return errors.New("service name must be a lowercase DNS label (letters, digits and internal hyphens; 1-40 characters)")
	}
	if !modulePathPattern.MatchString(opts.Module) || strings.Contains(opts.Module, "..") || strings.HasSuffix(opts.Module, "/") {
		return errors.New("module must be a valid import path such as github.com/acme/notifications")
	}
	if opts.OutputDir == "" {
		return errors.New("output directory must be set")
	}

	outputRoot, err := filepath.Abs(filepath.Clean(opts.OutputDir))
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}
	if outputRoot == string(filepath.Separator) {
		return errors.New("refusing to generate a service at the filesystem root")
	}

	rendered, err := renderFiles(templateData{Name: opts.Name, Module: opts.Module})
	if err != nil {
		return err
	}
	if err := ensureDestinationIsEmpty(outputRoot); err != nil {
		return err
	}

	for _, file := range rendered {
		target := filepath.Join(outputRoot, file.path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", filepath.Dir(target), err)
		}
		if err := os.WriteFile(target, file.data, file.mode); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	return nil
}

func renderFiles(data templateData) ([]renderedFile, error) {
	var rendered []renderedFile
	err := fs.WalkDir(templateFiles, "templates/go-service", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}

		relative, err := filepath.Rel("templates/go-service", filepath.FromSlash(path))
		if err != nil {
			return err
		}
		relative = strings.TrimSuffix(relative, ".tmpl")
		content, err := templateFiles.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded template %s: %w", path, err)
		}

		tmpl, err := template.New(path).Option("missingkey=error").Parse(string(content))
		if err != nil {
			return fmt.Errorf("parse template %s: %w", path, err)
		}
		var output strings.Builder
		if err := tmpl.Execute(&output, data); err != nil {
			return fmt.Errorf("render template %s: %w", path, err)
		}

		fileData := []byte(output.String())
		if strings.HasSuffix(relative, ".go") {
			fileData, err = format.Source(fileData)
			if err != nil {
				return fmt.Errorf("format generated Go file %s: %w", relative, err)
			}
		}

		mode := os.FileMode(0o644)
		if strings.HasSuffix(relative, ".sh") {
			mode = 0o755
		}
		rendered = append(rendered, renderedFile{
			path: filepath.Clean(relative),
			data: fileData,
			mode: mode,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("render service template: %w", err)
	}
	return rendered, nil
}

func ensureDestinationIsEmpty(path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect output directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path %s exists and is not a directory", path)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("read output directory: %w", err)
	}
	if len(entries) != 0 {
		return fmt.Errorf("output directory %s is not empty; choose another path (existing files are never overwritten)", path)
	}
	return nil
}
