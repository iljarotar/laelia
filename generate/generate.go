package generate

import (
	"fmt"
)

const (
	templatesDir = "templates"
	pagesDir     = "pages"
)

func Generate(src, dest string) error {
	if err := prepareBuildDir(dest); err != nil {
		return fmt.Errorf("prepare build directory %s: %w", dest, err)
	}

	if err := copyStatic(src, dest); err != nil {
		return fmt.Errorf("copy static files: %w", err)
	}

	r := &Renderer{
		SourceDir:    src,
		DestDir:      dest,
		PagesDir:     pagesDir,
		TemplatesDir: templatesDir,
	}

	if err := r.render(); err != nil {
		return fmt.Errorf("render: %w", err)
	}

	return nil
}
