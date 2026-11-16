package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	findings, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, finding := range findings {
		fmt.Fprintln(os.Stderr, finding)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func run(paths []string) ([]Finding, error) {
	if len(paths) == 0 {
		listed, err := trackedFiles()
		if err != nil {
			return nil, err
		}
		paths = listed
	}
	findings := []Finding{}
	for _, path := range paths {
		found, err := checkPath(path)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func trackedFiles() ([]string, error) {
	output, err := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	return strings.Fields(string(output)), nil
}

func checkPath(path string) ([]Finding, error) {
	extension := filepath.Ext(path)
	if extension != ".go" && extension != ".sql" {
		return []Finding{}, nil
	}
	source, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []Finding{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if extension == ".go" {
		return CheckGo(path, source)
	}
	return CheckSQL(path, source), nil
}
