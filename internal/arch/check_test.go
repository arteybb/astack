package arch

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arteybb/astack/templates"
)

func shippedConfig(t *testing.T) *Config {
	t.Helper()
	data, err := templates.FS.ReadFile("go/.astack.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestCheck(t *testing.T) {
	const (
		contract = "contract packages hold only interfaces, models and errors"
		impl     = "an impl may import contracts and platform, never another impl or the transport"
		api      = "api sees contracts only; only internal/server wires impls"
		platform = "platform is infra and imports nothing domain-side"
		cmd      = "cmd only calls internal/server"
		logging  = "log through internal/platform/logger"
		gin      = "gin stays inside internal/api"
	)
	tests := []struct {
		fixture string
		want    []string
	}{
		{fixture: "clean", want: nil},
		{fixture: "imports", want: []string{
			"cmd/app imports internal/api: " + cmd,
			"internal/api imports internal/server: " + api,
			"internal/api imports internal/services/user/userimpl: " + api,
			"internal/api imports log/slog: " + logging,
			"internal/platform/logger imports github.com/gin-gonic/gin: " + gin,
			"internal/platform/logger imports internal/services/order: " + platform,
			"internal/services/order/orderimpl imports internal/server: " + impl,
			"internal/services/user imports go.mongodb.org/mongo-driver/v2/mongo: " + contract,
			"internal/services/user imports internal/platform/logger: " + contract,
			"internal/services/user imports internal/services/order/orderimpl: " + contract,
			"internal/services/user imports net/http: " + contract,
			"internal/services/user/userimpl imports internal/server: " + impl,
			"internal/services/user/userimpl imports internal/services/order/orderimpl: " + impl,
		}},
		{fixture: "nesting", want: []string{
			"loops.go:17: " + nestWhy["for"],
			"loops.go:28: " + nestWhy["for"],
			"loops.go:29: " + nestWhy["for"],
			"loops.go:6: " + nestWhy["for"],
			"switches.go:19: " + nestWhy["switch"],
			"switches.go:6: " + nestWhy["switch"],
		}},
		{fixture: "structure", want: []string{
			`internal/services/user/getUser.go: file name must be snake_case (^[a-z0-9_]+\.go$)`,
			"internal/services/user/store: only userimpl and usertest may live under internal/services/user",
			`internal/util: package name "util" is banned; name the package after what it provides`,
		}},
	}
	cfg := shippedConfig(t)
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			vs, err := Check(filepath.Join("testdata", tt.fixture), cfg)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, v := range vs {
				got = append(got, v.String())
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestParseConfigRejects(t *testing.T) {
	tests := map[string]string{
		"unknown field": `{"stack":"go","moduleRoot":"internal/services","importz":[]}`,
		"other stack":   `{"stack":"rust","moduleRoot":"src"}`,
		"bad regexp":    `{"stack":"go","moduleRoot":"internal/services","imports":[{"from":"(","deny":[],"why":"x"}]}`,
		"no moduleRoot": `{"stack":"go"}`,
		"unknown nest":  `{"stack":"go","moduleRoot":"internal/services","noNested":["while"]}`,
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseConfig([]byte(input)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
