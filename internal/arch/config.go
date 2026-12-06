package arch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// Config is a parsed .astack.json. Build it with ParseConfig or LoadConfig so
// every rule regexp is compiled once and a bad pattern fails at load time.
type Config struct {
	moduleRoot string
	banned     map[string]bool
	imports    []importRule
	noNested   map[string]bool
}

type importRule struct {
	from *regexp.Regexp
	deny []*regexp.Regexp
	why  string
}

type rawConfig struct {
	Stack              string   `json:"stack"`
	ModuleRoot         string   `json:"moduleRoot"`
	BannedPackageNames []string `json:"bannedPackageNames"`
	NoNested           []string `json:"noNested"`
	Imports            []struct {
		From string   `json:"from"`
		Deny []string `json:"deny"`
		Why  string   `json:"why"`
	} `json:"imports"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, err := ParseConfig(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func ParseConfig(data []byte) (*Config, error) {
	var raw rawConfig
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	if raw.Stack != "go" {
		return nil, fmt.Errorf("stack %q is not supported (only \"go\")", raw.Stack)
	}
	if raw.ModuleRoot == "" {
		return nil, fmt.Errorf("moduleRoot is empty")
	}
	cfg := &Config{moduleRoot: raw.ModuleRoot, banned: map[string]bool{}, noNested: map[string]bool{}}
	for _, kind := range raw.NoNested {
		if _, ok := nestWhy[kind]; !ok {
			return nil, fmt.Errorf("noNested: unknown kind %q (want for or switch)", kind)
		}
		cfg.noNested[kind] = true
	}
	for _, name := range raw.BannedPackageNames {
		cfg.banned[name] = true
	}
	for i, r := range raw.Imports {
		from, err := regexp.Compile(r.From)
		if err != nil {
			return nil, fmt.Errorf("imports[%d].from: %w", i, err)
		}
		rule := importRule{from: from, why: r.Why}
		for j, d := range r.Deny {
			re, err := regexp.Compile(d)
			if err != nil {
				return nil, fmt.Errorf("imports[%d].deny[%d]: %w", i, j, err)
			}
			rule.deny = append(rule.deny, re)
		}
		cfg.imports = append(cfg.imports, rule)
	}
	return cfg, nil
}

func (c *Config) ModuleRoot() string { return c.moduleRoot }

func (c *Config) IsBanned(pkgName string) bool { return c.banned[pkgName] }
