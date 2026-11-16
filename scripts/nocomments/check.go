package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

type Finding struct {
	Path string
	Line int
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: komentar dilarang (RK-KOM-01)", f.Path, f.Line)
}

func CheckGo(path string, source []byte) ([]Finding, error) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, path, source, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if ast.IsGenerated(file) {
		return []Finding{}, nil
	}
	findings := []Finding{}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if !isGoDirective(comment.Text) {
				findings = append(findings, Finding{path, fileSet.Position(comment.Pos()).Line})
			}
		}
	}
	return findings, nil
}

func isGoDirective(text string) bool {
	return strings.HasPrefix(text, "//go:")
}

var allowedSQLAnnotation = regexp.MustCompile(
	`^\s*-- (\+goose (Up|Down|StatementBegin|StatementEnd|NO TRANSACTION)|name: \w+ :\w+)\s*$`,
)

func CheckSQL(path string, source []byte) []Finding {
	findings := []Finding{}
	scanner := sqlScanner{}
	for index, line := range strings.Split(strings.ReplaceAll(string(source), "\r\n", "\n"), "\n") {
		if allowedSQLAnnotation.MatchString(line) {
			continue
		}
		if scanner.lineHasComment(line) {
			findings = append(findings, Finding{path, index + 1})
		}
	}
	return findings
}

type sqlScanner struct {
	inString       bool
	inBlockComment bool
}

func (s *sqlScanner) lineHasComment(line string) bool {
	hasComment := s.inBlockComment
	for i := 0; i < len(line); i++ {
		next := byte(0)
		if i+1 < len(line) {
			next = line[i+1]
		}
		switch {
		case s.inBlockComment:
			if line[i] == '*' && next == '/' {
				s.inBlockComment = false
				i++
			}
		case s.inString:
			s.inString = line[i] != '\''
		case line[i] == '\'':
			s.inString = true
		case line[i] == '-' && next == '-':
			return true
		case line[i] == '/' && next == '*':
			s.inBlockComment = true
			hasComment = true
			i++
		}
	}
	return hasComment
}
