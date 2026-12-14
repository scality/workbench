package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// tenantDestinationsConfig is the default config with bucket notifications
// on and tenant destinations set to sub.
func tenantDestinationsConfig(sub bool) EnvironmentConfig {
	cfg := DefaultEnvironmentConfig()
	cfg.Features.BucketNotifications.Enabled = true
	cfg.Features.BucketNotifications.TenantDestinations = sub
	return cfg
}

// renderForTest renders one template with cfg and returns the output.
func renderForTest(t *testing.T, tmplPath string, cfg EnvironmentConfig) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), filepath.Base(tmplPath))
	if err := renderTemplateToFile(getTemplates(), tmplPath, cfg, out); err != nil {
		t.Fatalf("render %s: %v", tmplPath, err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read %s: %v", out, err)
	}
	return data
}

func TestCloudserverConfigTenantDestinations(t *testing.T) {
	tests := []struct {
		name string
		sub  bool
	}{
		{name: "switch on", sub: true},
		{name: "switch off", sub: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := renderForTest(t, "templates/cloudserver/config-v9.json", tenantDestinationsConfig(tt.sub))

			var parsed struct {
				NotificationDestinationAPI *struct {
					Enabled bool `json:"enabled"`
					Bucketd struct {
						Bootstrap []string `json:"bootstrap"`
					} `json:"bucketd"`
				} `json:"notificationDestinationApi"`
			}
			if err := json.Unmarshal(data, &parsed); err != nil {
				t.Fatalf("the rendered config is not JSON: %v", err)
			}

			api := parsed.NotificationDestinationAPI
			if !tt.sub {
				if api != nil {
					t.Fatalf("notificationDestinationApi = %+v, want no key", *api)
				}
				return
			}
			if api == nil {
				t.Fatal("notificationDestinationApi is missing")
			}
			if !api.Enabled {
				t.Error("notificationDestinationApi.enabled = false, want true")
			}
			if want := []string{"localhost:29000"}; !slices.Equal(api.Bucketd.Bootstrap, want) {
				t.Errorf("bucketd.bootstrap = %v, want %v", api.Bucketd.Bootstrap, want)
			}
		})
	}
}

func TestVaultSetupTenantAccount(t *testing.T) {
	tests := []struct {
		name string
		sub  bool
	}{
		{name: "switch on", sub: true},
		{name: "switch off", sub: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := string(renderForTest(t, "templates/vault/create-management-account.sh", tenantDestinationsConfig(tt.sub)))

			if !tt.sub {
				if strings.Contains(script, "testaccount2") {
					t.Error("the script creates testaccount2 with the switch off")
				}
				return
			}
			for _, want := range []string{"--name testaccount2", `--accountid "$TEST_ACCOUNT2_ID"`} {
				if !strings.Contains(script, want) {
					t.Errorf("the script does not contain %q", want)
				}
			}
		})
	}
}

// The switch adds one block to each template and changes nothing else: the
// switch-on render without its block is the switch-off render.
func TestTenantDestinationsAddOnlyTheirBlock(t *testing.T) {
	tests := []struct {
		name  string
		tmpl  string
		start string
		end   string
	}{
		{
			name:  "cloudserver config",
			tmpl:  "templates/cloudserver/config-v9.json",
			start: "\n    \"notificationDestinationApi\": {",
			end:   "\"bootstrap\": [\"localhost:29000\"]\n        }\n    },",
		},
		{
			name:  "vault setup script",
			tmpl:  "templates/vault/create-management-account.sh",
			start: "\n\n# === Create second test account ===",
			end:   "echo \"[setup] Second test account ready (accessKey=$TEST_ACCOUNT2_ACCESS_KEY)\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			on := string(renderForTest(t, tt.tmpl, tenantDestinationsConfig(true)))
			off := string(renderForTest(t, tt.tmpl, tenantDestinationsConfig(false)))

			first := strings.Index(on, tt.start)
			if first < 0 {
				t.Fatalf("the switch-on render has no %q", tt.start)
			}
			length := strings.Index(on[first:], tt.end)
			if length < 0 {
				t.Fatalf("the switch-on render has no %q after the block start", tt.end)
			}
			last := first + length + len(tt.end)

			if without := on[:first] + on[last:]; without != off {
				t.Errorf("the switch-on render without its block differs from the switch-off render:\n%s\n---\n%s", without, off)
			}
		})
	}
}

// Tenant destinations are a sub-option of bucket notifications. With bucket
// notifications off, the switch changes no template: the switch-on render is
// the switch-off render.
func TestTenantDestinationsWithoutBucketNotifications(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
	}{
		{name: "cloudserver config", tmpl: "templates/cloudserver/config-v9.json"},
		{name: "vault setup script", tmpl: "templates/vault/create-management-account.sh"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			on := DefaultEnvironmentConfig()
			on.Features.BucketNotifications.Enabled = false
			on.Features.BucketNotifications.TenantDestinations = true
			off := DefaultEnvironmentConfig()
			off.Features.BucketNotifications.Enabled = false

			onRender := string(renderForTest(t, tt.tmpl, on))
			offRender := string(renderForTest(t, tt.tmpl, off))
			if onRender != offRender {
				t.Errorf("with bucket notifications off, the switch-on render differs from the switch-off render:\n%s\n---\n%s", onRender, offRender)
			}
		})
	}
}

// The setup-vault image copies the Vault setup script when it is built, and
// up does not build it again. The service mounts the rendered script over the
// copy of the image, so a change of the switch reaches the next run.
func TestSetupVaultRunsTheRenderedScript(t *testing.T) {
	data := renderForTest(t, "templates/global/docker-compose.yaml", DefaultEnvironmentConfig())

	var compose struct {
		Services map[string]struct {
			Volumes []string `yaml:"volumes"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(data, &compose); err != nil {
		t.Fatalf("the compose file is not YAML: %v", err)
	}

	svc, ok := compose.Services["setup-vault"]
	if !ok {
		t.Fatal("the compose file has no setup-vault service")
	}
	mount := "./config/vault/create-management-account.sh:/opt/create-management-account.sh:ro"
	if !slices.Contains(svc.Volumes, mount) {
		t.Errorf("setup-vault volumes = %v, want %q", svc.Volumes, mount)
	}
}

// The image runs the setup script as its command, so the mounted copy must be
// executable. An earlier run may have written the file without the mode.
func TestVaultSetupScriptIsExecutable(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "vault", "create-management-account.sh")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatalf("create the vault folder: %v", err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatalf("write an old script: %v", err)
	}

	if err := generateVaultConfig(DefaultEnvironmentConfig(), dir); err != nil {
		t.Fatalf("generateVaultConfig() error = %v", err)
	}

	info, err := os.Stat(script)
	if err != nil {
		t.Fatalf("stat the script: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o755 {
		t.Errorf("script mode = %o, want 755", mode)
	}
}
