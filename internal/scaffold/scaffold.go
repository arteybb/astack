// Package scaffold copies project templates and generates modules.
package scaffold

import (
	"bufio"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/arteybb/astack/internal/arch"
	"github.com/arteybb/astack/templates"
)

//go:embed module
var moduleFS embed.FS

// Init copies the stack's templates into dir, never overwriting a file.
func Init(stack, dir string, out io.Writer) error {
	if stack != "go" {
		return fmt.Errorf("stack %q is not supported (only \"go\")", stack)
	}
	mod, err := modulePath(dir)
	if err != nil {
		return err
	}
	replacer := strings.NewReplacer("{{.Module}}", mod)
	return fs.WalkDir(templates.FS, stack, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := templates.FS.ReadFile(p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, stack+"/")
		return create(dir, rel, []byte(replacer.Replace(string(data))), out)
	})
}

var moduleName = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

var moduleFiles = []struct{ tmpl, dst string }{
	{"contract.go.tmpl", "{{.Name}}.go"},
	{"model.go.tmpl", "model.go"},
	{"errors.go.tmpl", "errors.go"},
	{"service.go.tmpl", "{{.Name}}impl/service.go"},
}

// NewModule creates the contract and impl packages for name under the
// moduleRoot configured in root/.astack.json.
func NewModule(root, name string, out io.Writer) error {
	switch {
	case !moduleName.MatchString(name):
		return fmt.Errorf("module name %q must match %s", name, moduleName)
	case token.IsKeyword(name):
		return fmt.Errorf("module name %q is a Go keyword", name)
	}
	cfg, err := arch.LoadConfig(filepath.Join(root, ".astack.json"))
	if err != nil {
		return fmt.Errorf("%w (run astack new-module from the repo root after astack init)", err)
	}
	if cfg.IsBanned(name) {
		return fmt.Errorf("module name %q is in bannedPackageNames", name)
	}
	mod, err := modulePath(root)
	if err != nil {
		return err
	}
	moduleDir := path.Join(cfg.ModuleRoot(), name)
	if _, err := os.Stat(filepath.Join(root, moduleDir)); err == nil {
		return fmt.Errorf("module %s already exists", moduleDir)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	replacer := strings.NewReplacer(
		"{{.Module}}", mod,
		"{{.ModuleRoot}}", cfg.ModuleRoot(),
		"{{.Name}}", name,
		"{{.Type}}", strings.ToUpper(name[:1])+name[1:],
	)
	for _, f := range moduleFiles {
		data, err := moduleFS.ReadFile("module/" + f.tmpl)
		if err != nil {
			return err
		}
		rel := path.Join(moduleDir, replacer.Replace(f.dst))
		if err := create(root, rel, []byte(replacer.Replace(string(data))), out); err != nil {
			return err
		}
	}
	return nil
}

// create writes root/rel unless it exists. O_EXCL makes the no-overwrite
// guarantee hold even if the file appears between check and write.
func create(root, rel string, data []byte, out io.Writer) error {
	dst := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if strings.HasSuffix(rel, ".sh") {
		perm = 0o755
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if errors.Is(err, fs.ErrExist) {
		_, err = fmt.Fprintf(out, "skip %s (exists)\n", rel)
		return err
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "create %s\n", rel)
	return err
}

func modulePath(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("%w (run go mod init first)", err)
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module")
		if !ok || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
			continue
		}
		rest, _, _ = strings.Cut(rest, "//")
		rest = strings.TrimSpace(rest)
		if unquoted, err := strconv.Unquote(rest); err == nil {
			rest = unquoted
		}
		if rest != "" {
			return rest, nil
		}
	}
	return "", fmt.Errorf("%s: no module directive", filepath.Join(dir, "go.mod"))
}
