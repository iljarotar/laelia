package generate

import (
	"fmt"
	"html/template"
	"log"
	"os"
	"path"
)

const (
	ContentKey   = "content"
	TemplatesKey = "templates"
)

type (
	frontmatterData map[string]any
)

func (r *Renderer) template(dest string, data frontmatterData) error {
	tmpls, err := templatesFromData(data)
	if err != nil {
		return err
	}

	tmpl, err := template.ParseFiles(r.templatesFullPaths(tmpls)...)
	if err != nil {
		return fmt.Errorf("failed to parse template files: %w", err)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer func() {
		if err := out.Close(); err != nil {
			log.Printf("failed to close %s: %v", dest, err)
		}
	}()

	return tmpl.Execute(out, data)
}

func (r *Renderer) templatesFullPaths(templates []string) []string {
	var tmpls []string
	for _, tmpl := range templates {
		tmpls = append(tmpls, path.Join(r.SourceDir, r.TemplatesDir, tmpl))
	}
	return tmpls
}

func templatesFromData(data frontmatterData) ([]string, error) {
	var tmpls []string

	templates, ok := data["templates"]
	if !ok {
		return nil, nil
	}

	templates, ok = templates.([]any)
	if !ok {
		return nil, fmt.Errorf("templates must be a list of filenames")
	}

	for _, tmpl := range templates.([]any) {
		tmpls = append(tmpls, fmt.Sprint(tmpl))
	}

	return tmpls, nil
}
