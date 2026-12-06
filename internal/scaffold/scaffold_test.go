package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/proj // comment\n\ngo 1.27\n")
	return dir
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInitNeverOverwrites(t *testing.T) {
	dir := newProject(t)
	write(t, filepath.Join(dir, "docs/architecture.md"), "mine\n")

	var out bytes.Buffer
	if err := Init("go", dir, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "skip docs/architecture.md (exists)\n") {
		t.Errorf("missing skip line:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "create .golangci.yml\n") {
		t.Errorf("missing create line:\n%s", out.String())
	}
	if got := read(t, filepath.Join(dir, "docs/architecture.md")); got != "mine\n" {
		t.Errorf("docs/architecture.md overwritten: %q", got)
	}
	if got := read(t, filepath.Join(dir, ".golangci.yml")); !strings.Contains(got, "- \"example.com/proj\"\n") || strings.Contains(got, "{{") {
		t.Errorf(".golangci.yml module not substituted:\n%s", got)
	}
	if info, err := os.Stat(filepath.Join(dir, "scripts/commit-msg.sh")); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("commit-msg.sh not executable: %v %v", info, err)
	}

	out.Reset()
	if err := Init("go", dir, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "create ") {
		t.Errorf("second init created files:\n%s", out.String())
	}
}

func TestNewModule(t *testing.T) {
	dir := newProject(t)
	if err := Init("go", dir, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := NewModule(dir, "user", &out); err != nil {
		t.Fatal(err)
	}
	want := "create internal/services/user/user.go\n" +
		"create internal/services/user/model.go\n" +
		"create internal/services/user/errors.go\n" +
		"create internal/services/user/userimpl/service.go\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	impl := read(t, filepath.Join(dir, "internal/services/user/userimpl/service.go"))
	for _, s := range []string{`"example.com/proj/internal/services/user"`, "var _ user.Service = (*Service)(nil)", "func ProvideService("} {
		if !strings.Contains(impl, s) {
			t.Errorf("service.go lacks %q:\n%s", s, impl)
		}
	}

	for _, name := range []string{"user", "User", "get_user", "9lives", "func", "util", ""} {
		if err := NewModule(dir, name, &bytes.Buffer{}); err == nil {
			t.Errorf("NewModule(%q) succeeded, want refusal", name)
		}
	}
}
