package generate

import (
	"fmt"
	htmltemplate "html/template"
	"log"
	"os"
	"path"
)

type (
	frontmatterData struct {
		Templates []string
		Data
	}

	templateData struct {
		Content htmltemplate.HTML
		Data
	}

	Data map[string]any
)

func (r *Renderer) template(dest string, d templateData, tmpls []string) error {
	tmpl, err := htmltemplate.New(tmpls[0]).ParseFiles(r.templatesFullPaths(tmpls)...)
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

	return tmpl.Execute(out, d)
}

func (r *Renderer) templatesFullPaths(templates []string) []string {
	var tmpls []string
	for _, tmpl := range templates {
		tmpls = append(tmpls, path.Join(r.SourceDir, r.TemplatesDir, tmpl))
	}
	return tmpls
}
