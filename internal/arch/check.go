// Package arch checks a Go module against the import and structure rules in
// .astack.json.
package arch

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Violation is either an import violation (Import set) or a structure
// violation (Import empty) at Path.
type Violation struct {
	Path   string
	Import string
	Why    string
}

func (v Violation) String() string {
	if v.Import != "" {
		return fmt.Sprintf("%s imports %s: %s", v.Path, v.Import, v.Why)
	}
	return fmt.Sprintf("%s: %s", v.Path, v.Why)
}

// Package is a package path relative to the module root ("." for the root)
// and its non-test imports, with in-module imports also made relative.
type Package struct {
	Path    string
	Imports []string
}

// Check loads the packages and .go files under dir and returns every
// violation, sorted.
func Check(dir string, cfg *Config) ([]Violation, error) {
	pkgs, err := listPackages(dir)
	if err != nil {
		return nil, err
	}
	files, err := goFiles(dir)
	if err != nil {
		return nil, err
	}
	vs := append(checkImports(cfg, pkgs), checkStructure(cfg, files)...)
	if len(cfg.noNested) > 0 {
		vs = append(vs, checkNesting(dir, files, cfg.noNested)...)
	}
	slices.SortFunc(vs, func(a, b Violation) int { return strings.Compare(a.String(), b.String()) })
	return slices.Compact(vs), nil
}

func checkImports(cfg *Config, pkgs []Package) []Violation {
	var vs []Violation
	for _, p := range pkgs {
		for _, rule := range cfg.imports {
			if !rule.from.MatchString(p.Path) {
				continue
			}
			for _, imp := range p.Imports {
				if matchesAny(rule.deny, imp) {
					vs = append(vs, Violation{Path: p.Path, Import: imp, Why: rule.why})
				}
			}
		}
	}
	return vs
}

func matchesAny(res []*regexp.Regexp, s string) bool {
	for _, re := range res {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

var goFileName = regexp.MustCompile(`^[a-z0-9_]+\.go$`)

// checkStructure takes slash-separated .go file paths relative to the module
// root.
func checkStructure(cfg *Config, files []string) []Violation {
	var vs []Violation
	seen := map[string]bool{}
	report := func(p, why string) {
		if !seen[p] {
			seen[p] = true
			vs = append(vs, Violation{Path: p, Why: why})
		}
	}
	rootPrefix := cfg.moduleRoot + "/"
	for _, f := range files {
		dir, name := path.Split(f)
		dir = strings.TrimSuffix(dir, "/")
		if !goFileName.MatchString(name) {
			report(f, "file name must be snake_case ("+goFileName.String()+")")
		}
		if base := path.Base(dir); dir != "" && cfg.IsBanned(base) {
			report(dir, fmt.Sprintf("package name %q is banned; name the package after what it provides", base))
		}
		rest, ok := strings.CutPrefix(dir, rootPrefix)
		if !ok {
			continue
		}
		parts := strings.Split(rest, "/")
		if len(parts) < 2 {
			continue
		}
		module, sub := parts[0], parts[1]
		if sub != module+"impl" && sub != module+"test" {
			report(rootPrefix+module+"/"+sub, fmt.Sprintf("only %simpl and %stest may live under %s%s", module, module, rootPrefix, module))
		}
	}
	return vs
}
