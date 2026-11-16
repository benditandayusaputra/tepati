package mail

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"strings"
	"text/template"
)

//go:embed templates/*.txt
var templateFiles embed.FS

const subjectPrefix = "Subject: "

var ErrUnknownTemplate = errors.New("unknown email template")

type Message struct {
	To      string
	Subject string
	Body    string
}

type Renderer struct {
	templates *template.Template
}

func NewRenderer() (Renderer, error) {
	templates, err := template.New("mail").Option("missingkey=error").ParseFS(templateFiles, "templates/*.txt")
	if err != nil {
		return Renderer{}, fmt.Errorf("parse email templates: %w", err)
	}
	return Renderer{templates: templates}, nil
}

func (r Renderer) Render(to, name string, payload map[string]string) (Message, error) {
	selected := r.templates.Lookup(name + ".txt")
	if selected == nil {
		return Message{}, fmt.Errorf("%w: %s", ErrUnknownTemplate, name)
	}
	var output bytes.Buffer
	if err := selected.Execute(&output, payload); err != nil {
		return Message{}, fmt.Errorf("render %s: %w", name, err)
	}
	subjectLine, body, _ := strings.Cut(output.String(), "\n")
	return Message{To: to, Subject: strings.TrimPrefix(subjectLine, subjectPrefix), Body: strings.TrimLeft(body, "\n")}, nil
}
