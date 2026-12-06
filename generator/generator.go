package generator

import (
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"slices"
)

func Generate(src, dest string) error {
	const (
		static = "static"
	)

	if err := prepareBuildDir(dest); err != nil {
		return fmt.Errorf("failed to prepare build directory %s: %w", dest, err)
	}

	files, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(files, func(f os.DirEntry) bool {
		return f.Name() == static && f.IsDir()
	})
	if idx >= 0 {
		if err := copyDir(path.Join(src, files[idx].Name()), dest); err != nil {
			return fmt.Errorf("failed to copy static files: %w", err)
		}
	}

	return nil
}

func copyDir(src, dest string) error {
	err := os.MkdirAll(dest, os.ModePerm)
	if err != nil {
		return fmt.Errorf("mkdir %s: %w", dest, err)
	}

	files, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("read directory %s: %w", src, err)
	}

	for _, file := range files {
		if !file.IsDir() {
			if err := copyFile(path.Join(src, file.Name()), path.Join(dest, path.Base(file.Name()))); err != nil {
				return fmt.Errorf("copy file %s: %w", file.Name(), err)
			}
			continue
		}

		if err := copyDir(path.Join(src, file.Name()), path.Join(dest, path.Base(file.Name()))); err != nil {
			return fmt.Errorf("copy dir %s: %w", file.Name(), err)
		}
		continue
	}

	return nil
}

func copyFile(src, dest string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open file %s: %w", src, err)
	}
	defer func() {
		if err := srcFile.Close(); err != nil {
			log.Printf("failed to close %s: %v", srcFile.Name(), err)
		}
	}()

	destFile, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create file %s: %w", dest, err)
	}
	defer func() {
		if err := destFile.Close(); err != nil {
			log.Printf("failed to close %s: %v", destFile.Name(), err)
		}
	}()

	_, err = io.Copy(destFile, srcFile)
	if err != nil {
		return err
	}

	return nil
}

func prepareBuildDir(build string) error {
	if err := os.RemoveAll(build); err != nil {
		return err
	}
	return os.Mkdir(build, os.ModePerm)
}
