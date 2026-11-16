package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const coauthorsFile = ".githooks/coauthors.txt"

const usage = "pakai: commitmsg file <berkas> | commitmsg range <rentang> | commitmsg pr <berkas-judul> <berkas-isi>"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	coauthors, err := readCoauthors()
	if err != nil {
		return err
	}
	switch args[0] {
	case "file":
		return checkFile(args[1], coauthors)
	case "range":
		return checkRange(args[1], coauthors)
	case "pr":
		return checkPullRequest(args[1:], coauthors)
	default:
		return errors.New(usage)
	}
}

func readCoauthors() ([]string, error) {
	content, err := os.ReadFile(coauthorsFile)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", coauthorsFile, err)
	}
	return strings.Fields(string(content)), nil
}

func checkFile(path string, coauthors []string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read commit message %s: %w", path, err)
	}
	return report("pesan commit", Check(string(content), coauthors))
}

func checkRange(revisionRange string, coauthors []string) error {
	output, err := exec.Command("git", "log", "--format=%H%n%B%x00", revisionRange).Output()
	if err != nil {
		return fmt.Errorf("git log %s: %w", revisionRange, err)
	}
	var failed bool
	for entry := range strings.SplitSeq(string(output), "\x00") {
		hash, message, found := strings.Cut(strings.TrimLeft(entry, "\n"), "\n")
		if !found {
			continue
		}
		if report("commit "+hash[:12], Check(message, coauthors)) != nil {
			failed = true
		}
	}
	if failed {
		return errors.New("ada commit yang melanggar RK-GIT-02 sampai RK-GIT-04")
	}
	return nil
}

func checkPullRequest(paths []string, coauthors []string) error {
	if len(paths) != 2 {
		return errors.New(usage)
	}
	title, err := os.ReadFile(paths[0])
	if err != nil {
		return fmt.Errorf("read PR title: %w", err)
	}
	body, err := os.ReadFile(paths[1])
	if err != nil {
		return fmt.Errorf("read PR body: %w", err)
	}
	violations := Check(strings.TrimSpace(string(title)), coauthors)
	violations = append(violations, CheckPullRequestBody(string(body))...)
	return report("PR", violations)
}

func report(subject string, violations []Violation) error {
	if len(violations) == 0 {
		return nil
	}
	fmt.Fprintf(os.Stderr, "%s ditolak:\n", subject)
	for _, violation := range violations {
		fmt.Fprintf(os.Stderr, "  - %s\n", violation)
	}
	return errors.New(subject + " melanggar aturan commit")
}
