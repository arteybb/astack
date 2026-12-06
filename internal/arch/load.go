package arch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

type listedPackage struct {
	ImportPath string
	Imports    []string
	Module     *struct{ Path string }
}

// listPackages uses -e so packages that fail to compile still report the
// imports go list could parse; the build failure is make check's job.
func listPackages(dir string) ([]Package, error) {
	cmd := exec.Command("go", "list", "-e", "-json=ImportPath,Imports,Module", "./...")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list in %s: %w\n%s", dir, err, stderr.String())
	}
	var pkgs []Package
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var lp listedPackage
		if err := dec.Decode(&lp); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		mod := ""
		if lp.Module != nil {
			mod = lp.Module.Path
		}
		p := Package{Path: relative(mod, lp.ImportPath)}
		for _, imp := range lp.Imports {
			p.Imports = append(p.Imports, relative(mod, imp))
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

func relative(mod, importPath string) string {
	if mod == "" {
		return importPath
	}
	if importPath == mod {
		return "."
	}
	if rest, ok := strings.CutPrefix(importPath, mod+"/"); ok {
		return rest
	}
	return importPath
}

// goFiles skips the same directories the go tool ignores.
func goFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != dir && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(name) != ".go" {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	return files, err
}
