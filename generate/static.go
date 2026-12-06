package generate

import (
	"io"
	"log"
	"os"
	"path"
	"slices"
)

func copyStatic(src, dest string) error {
	const (
		static = "static"
	)

	files, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(files, func(f os.DirEntry) bool {
		return f.Name() == static && f.IsDir()
	})
	if idx >= 0 {
		if err := copyDir(path.Join(src, files[idx].Name()), dest); err != nil {
			return err
		}
	}

	return nil
}

func copyDir(src, dest string) error {
	err := os.MkdirAll(dest, os.ModePerm)
	if err != nil {
		return err
	}

	files, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, file := range files {
		if !file.IsDir() {
			if err := copyFile(path.Join(src, file.Name()), path.Join(dest, path.Base(file.Name()))); err != nil {
				return err
			}
			continue
		}

		if err := copyDir(path.Join(src, file.Name()), path.Join(dest, path.Base(file.Name()))); err != nil {
			return err
		}
		continue
	}

	return nil
}

func copyFile(src, dest string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() {
		if err := srcFile.Close(); err != nil {
			log.Printf("failed to close %s: %v", srcFile.Name(), err)
		}
	}()

	destFile, err := os.Create(dest)
	if err != nil {
		return err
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
