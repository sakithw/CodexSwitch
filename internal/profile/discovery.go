package profile

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func marker(name string) bool {
	switch name {
	case ".git", "go.mod", "package.json", "pyproject.toml", "cargo.toml", "pom.xml":
		return true
	}
	return strings.HasSuffix(name, ".sln") || strings.HasSuffix(name, ".code-workspace")
}
func skip(name string) bool {
	switch name {
	case "node_modules", "vendor", "build", "out", "dist", "target", "bin", "obj", "cache", "__pycache__", "venv", "env", "packages", "coverage", "deps", "bower_components", "generated", "debug", "release":
		return true
	}
	return strings.HasPrefix(name, ".")
}

// DiscoverProjects never follows directory links or opens marker contents.
// Return partial results explicitly on access errors and budget exhaustion.
func DiscoverProjects(ctx context.Context, root string) (found []string, partial bool, err error) {
	root = filepath.Clean(root)
	if filepath.Dir(root) == root || !ValidPath(root) {
		return nil, false, errors.New("choose a project parent below the drive or share root")
	}
	budget := 50000
	var visit func(string, int) error
	visit = func(path string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !directory(path) {
			return errors.New("folder missing, inaccessible or redirected")
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		marked := false
		for budget > 0 {
			entries, err := f.ReadDir(min(budget, 128))
			budget -= len(entries)
			for _, entry := range entries {
				if e := ctx.Err(); e != nil {
					return e
				}
				name := strings.ToLower(entry.Name())
				if !marked && marker(name) && (!entry.IsDir() || name == ".git") {
					found = append(found, path)
					marked = true
				}
				if depth < 3 && entry.IsDir() && !skip(name) && entry.Type()&os.ModeSymlink == 0 && budget > 0 {
					if e := visit(filepath.Join(path, entry.Name()), depth+1); e != nil {
						if ctx.Err() != nil {
							return ctx.Err()
						}
						partial = true
					}
				}
			}
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
		}
		partial = true
		return nil
	}
	err = visit(root, 0)
	return
}
