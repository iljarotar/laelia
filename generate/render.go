package generate

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

func render(src, dest string) error {
	const (
		templates = "templates"
		pages     = "pages"
	)

	files, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(files, func(f os.DirEntry) bool {
		return f.Name() == pages && f.IsDir()
	})
	if idx >= 0 {
		if err := renderPages(path.Join(src, files[idx].Name()), dest); err != nil {
			return err
		}
	}

	return nil
}

func renderPages(pages, dest string) error {
	files, err := os.ReadDir(pages)
	if err != nil {
		return err
	}

	for _, file := range files {
		if !file.IsDir() {
			src := path.Join(pages, file.Name())
			fileName := fmt.Sprintf("%s.html", strings.TrimSuffix(file.Name(), ".md"))
			if err := renderPage(src, path.Join(dest, fileName)); err != nil {
				return err
			}
			continue
		}

		err := os.MkdirAll(path.Join(dest, file.Name()), os.ModePerm)
		if err != nil {
			return err
		}

		if err := renderPages(path.Join(pages, file.Name()), path.Join(dest, file.Name())); err != nil {
			return err
		}
	}

	return nil
}

func renderPage(page, dest string) error {
	source, err := os.ReadFile(page)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	p := parser.New()
	r := html.New()

	doc := p.Parse(source)
	if err := r.Render(&buf, source, doc); err != nil {
		return err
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

	_, err = out.Write(buf.Bytes())
	if err != nil {
		return err
	}

	return nil
}
