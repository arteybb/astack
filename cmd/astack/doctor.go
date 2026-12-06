package main

import (
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
)

type tool struct {
	name    string
	args    []string
	version *regexp.Regexp
	require func(version string) error
}

var tools = []tool{
	{name: "go", args: []string{"version"}, version: regexp.MustCompile(`go(\d+\.\d+(?:\.\d+)?)`)},
	{
		name: "golangci-lint", args: []string{"--version"}, version: regexp.MustCompile(`version v?(\S+)`),
		require: func(v string) error {
			if !strings.HasPrefix(v, "2.") {
				return fmt.Errorf("need v2, got %s", v)
			}
			return nil
		},
	},
	{name: "lefthook", args: []string{"version"}, version: regexp.MustCompile(`v?(\d+\.\d+\.\d+)`)},
	{name: "govulncheck", args: []string{"-version"}, version: regexp.MustCompile(`govulncheck@v?(\S+)`)},
	{name: "jq", args: []string{"--version"}, version: regexp.MustCompile(`jq-(\S+)`)},
}

func doctor(stdout io.Writer) int {
	code := 0
	for _, t := range tools {
		status, detail := t.probe()
		if status != "ok" {
			code = 1
		}
		_, _ = fmt.Fprintf(stdout, "%-8s %-14s %s\n", status, t.name, detail)
	}
	return code
}

func (t tool) probe() (status, detail string) {
	path, err := exec.LookPath(t.name)
	if err != nil {
		return "missing", "not on PATH"
	}
	out, err := exec.Command(path, t.args...).CombinedOutput()
	if err != nil {
		return "broken", fmt.Sprintf("%s %s: %v", path, strings.Join(t.args, " "), err)
	}
	m := t.version.FindSubmatch(out)
	if m == nil {
		return "unknown", path + ": cannot parse version"
	}
	v := string(m[1])
	if t.require != nil {
		if err := t.require(v); err != nil {
			return "wrong", fmt.Sprintf("%s (%s)", v, err)
		}
	}
	return "ok", fmt.Sprintf("%s (%s)", v, path)
}
