package generate

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"go.abhg.dev/goldmark/frontmatter"
)

type (
	Renderer struct {
		SourceDir    string
		DestDir      string
		PagesDir     string
		TemplatesDir string
	}
)

func (r *Renderer) render() error {
	files, err := os.ReadDir(r.SourceDir)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(files, func(f os.DirEntry) bool {
		return f.Name() == pagesDir && f.IsDir()
	})
	if idx >= 0 {
		if err := r.renderPages(path.Join(r.SourceDir, files[idx].Name()), r.DestDir); err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) renderPages(pages, dest string) error {
	files, err := os.ReadDir(pages)
	if err != nil {
		return err
	}

	for _, file := range files {
		if !file.IsDir() {
			src := path.Join(pages, file.Name())
			fileName := fmt.Sprintf("%s.html", strings.TrimSuffix(file.Name(), ".md"))
			if err := r.renderPage(src, path.Join(dest, fileName)); err != nil {
				return err
			}
			continue
		}

		err := os.MkdirAll(path.Join(dest, file.Name()), os.ModePerm)
		if err != nil {
			return err
		}

		if err := r.renderPages(path.Join(pages, file.Name()), path.Join(dest, file.Name())); err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) renderPage(page, dest string) error {
	var (
		buf  bytes.Buffer
		data frontmatterData

		md = goldmark.New(
			goldmark.WithExtensions(
				&frontmatter.Extender{},
				extension.NewTable(),
			),
			goldmark.WithRendererOptions(
				html.WithUnsafe(),
			),
		)
		ctx = parser.NewContext()
	)

	source, err := os.ReadFile(page)
	if err != nil {
		return err
	}

	if err := md.Convert([]byte(source), &buf, parser.WithContext(ctx)); err != nil {
		return err
	}

	fm := frontmatter.Get(ctx)
	if fm == nil {
		return writeFile(dest, buf.Bytes())
	}

	if err := fm.Decode(&data); err != nil {
		return err
	}

	if data[TemplatesKey] == nil {
		return writeFile(dest, buf.Bytes())
	}

	data[ContentKey] = template.HTML(buf.Bytes())

	return r.template(dest, data)
}

func writeFile(path string, content []byte) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if err := out.Close(); err != nil {
			log.Printf("failed to close %s: %v", path, err)
		}
	}()

	_, err = out.Write(content)
	if err != nil {
		return err
	}

	return nil
}
