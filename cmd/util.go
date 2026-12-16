package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/hashicorp/go-multierror"

	"github.com/scality/workbench"
)

func getTemplates() fs.FS {
	if CLI.TemplatesDir != "" {
		return os.DirFS(CLI.TemplatesDir)
	}

	return workbench.ConfigTemplates
}

func templateFile(templates fs.FS, path string, data any) ([]byte, error) {
	tmpl, err := template.New(filepath.Base(path)).Funcs(sprig.FuncMap()).ParseFS(templates, path)
	if err != nil {
		return nil, err
	}
	buf := bytes.NewBuffer(nil)
	if err := tmpl.Execute(buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderTemplateToFile(templates fs.FS, tmplPath string, data any, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	rendered, err := templateFile(templates, tmplPath, data)
	if err != nil {
		return fmt.Errorf("failed to template %s: %w", tmplPath, err)
	}

	if err := os.WriteFile(outPath, rendered, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", outPath, err)
	}

	return nil
}

func renderTemplates(cfg EnvironmentConfig, srcDir, destDir string, templates []string) error {
	templateFS := getTemplates()
	for _, tmpl := range templates {
		templatePath := filepath.Join(srcDir, tmpl)
		outputPath := filepath.Join(destDir, tmpl)
		if err := renderTemplateToFile(templateFS, templatePath, cfg, outputPath); err != nil {
			return fmt.Errorf("failed to render template %s: %w", tmpl, err)
		}
	}
	return nil
}

func getComposeProfiles(cfg EnvironmentConfig) []string {
	profiles := []string{"base"}

	if cfg.Features.Scuba.Enabled {
		profiles = append(profiles, "feature-scuba")
	}

	if cfg.Features.BucketNotifications.Enabled {
		profiles = append(profiles, "feature-notifications")

		if cfg.Features.BucketNotifications.TenantDestinations {
			profiles = append(profiles, "feature-tenant-destinations")
		}
	}

	if cfg.Features.Utapi.Enabled {
		if cfg.Features.Utapi.V2 {
			profiles = append(profiles, "feature-utapi-v2")
		} else {
			profiles = append(profiles, "feature-utapi")
		}
	}

	if cfg.Features.Migration.Enabled {
		profiles = append(profiles, "feature-migration")
	}

	if cfg.Features.CrossRegionReplication.Enabled {
		profiles = append(profiles, "feature-crr")
	}

	if cfg.Features.AccessLogging.Enabled {
		profiles = append(profiles, "feature-access-logging")
	}

	if cfg.Features.S3Frontend.Enabled {
		profiles = append(profiles, "feature-s3-frontend")
	}

	if cfg.Features.Lifecycle.Enabled {
		profiles = append(profiles, "feature-lifecycle")
	}

	if cfg.Features.RateLimiting.Enabled {
		profiles = append(profiles, "feature-rate-limiting")
	}

	return profiles
}

func buildDockerComposeCommand(cfg EnvironmentConfig, args ...string) []string {
	profiles := getComposeProfiles(cfg)

	dockerComposeCmd := []string{
		"docker",
		"compose",
		"--env-file",
		"defaults.env",
	}

	for _, profile := range profiles {
		dockerComposeCmd = append(dockerComposeCmd, "--profile", profile)
	}

	return append(dockerComposeCmd, args...)
}

func copyFile(src, dest string) (err error) {
	source, err := os.Open(src)
	if err != nil {
		return
	}

	defer func() {
		inErr := source.Close()
		if inErr != nil {
			err = multierror.Append(err, inErr)
		}
	}()

	destination, err := os.Create(dest)
	if err != nil {
		return
	}

	defer func() {
		inErr := destination.Close()
		if inErr != nil {
			err = multierror.Append(err, inErr)
		}
	}()

	_, err = io.Copy(destination, source)
	return
}

// detectCloudserverVersion extracts the major version from a cloudserver image tag.
// Returns "v7" for version 7.x images (e.g., 7.70.77), "v9" for version 9+ images.
// Only recognizes semver-style tags (digits followed by a dot). Git SHAs and other
// non-semver tags default to "v9".
func detectCloudserverVersion(image string) string {
	parts := strings.Split(image, ":")
	if len(parts) < 2 || parts[1] == "" {
		return "v9"
	}

	tag := parts[1]

	if len(tag) > 0 && tag[0] >= '0' && tag[0] <= '9' {
		// Find where the first non-digit character appears
		endIdx := 0
		for endIdx < len(tag) && tag[endIdx] >= '0' && tag[endIdx] <= '9' {
			endIdx++
		}

		// Must have a dot after the major version to be considered semver
		// This prevents git SHAs like "7aae6b6..." from being detected as v7
		if endIdx > 0 && endIdx < len(tag) && tag[endIdx] == '.' {
			majorVersionStr := tag[0:endIdx]
			if majorVersion, err := strconv.Atoi(majorVersionStr); err == nil {
				if majorVersion == 7 {
					return "v7"
				}
				if majorVersion >= 9 {
					return "v9"
				}
			}
		}
	}

	// Default to v9 for non-semver tags (latest, dev, git SHAs, etc.)
	return "v9"
}
