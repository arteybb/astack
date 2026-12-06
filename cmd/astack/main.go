// Command astack installs Go project templates, scaffolds modules and checks
// architecture rules.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/arteybb/astack/internal/arch"
	"github.com/arteybb/astack/internal/scaffold"
)

const usage = `usage:
  astack init go [dir]        copy the Go project templates into dir (default .)
  astack new-module <name>    create internal/services/<name> and <name>impl
  astack check [dir]          check import and structure rules from .astack.json
  astack doctor               report required tools on PATH
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	var err error
	switch {
	case cmd == "init" && (len(args) == 1 || len(args) == 2):
		err = scaffold.Init(args[0], argOr(args[1:], "."), stdout)
	case cmd == "new-module" && len(args) == 1:
		err = scaffold.NewModule(".", args[0], stdout)
	case cmd == "check" && len(args) <= 1:
		return check(argOr(args, "."), stdout, stderr)
	case cmd == "doctor" && len(args) == 0:
		return doctor(stdout)
	default:
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "astack %s: %v\n", cmd, err)
		return 1
	}
	return 0
}

func argOr(args []string, def string) string {
	if len(args) > 0 {
		return args[0]
	}
	return def
}

func check(dir string, stdout, stderr io.Writer) int {
	cfg, err := arch.LoadConfig(filepath.Join(dir, ".astack.json"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "astack check: %v\n", err)
		return 1
	}
	vs, err := arch.Check(dir, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "astack check: %v\n", err)
		return 1
	}
	for _, v := range vs {
		_, _ = fmt.Fprintln(stdout, v)
	}
	if len(vs) > 0 {
		return 1
	}
	return 0
}
