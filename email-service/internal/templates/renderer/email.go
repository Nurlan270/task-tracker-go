package renderer

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates"
)

type EmailRenderer struct {
	templates *template.Template
}

func NewEmailRenderer() (*EmailRenderer, error) {
	tmpl, err := template.New("").
		Funcs(template.FuncMap{
			"sub": func(a, b int) int {
				return a - b
			},
		}).
		ParseFS(templates.EmailsFS, "emails/*.html")
	if err != nil {
		return nil, fmt.Errorf("error parsing templates: %w", err)
	}

	return &EmailRenderer{
		templates: tmpl,
	}, nil
}

func (r *EmailRenderer) Render(name string, data any) (string, error) {
	var buf bytes.Buffer

	if err := r.templates.ExecuteTemplate(&buf, name, data); err != nil {
		return "", fmt.Errorf("error rendering template %s: %w", name, err)
	}

	return buf.String(), nil
}
