package main

import (
	"os"
	"path/filepath"
	"testing"
)

// An environment created before the records metadata cluster existed has
// no records_metadata block. The cluster must still get an image and ports.
func TestLoadRecordsMetadataDefaults(t *testing.T) {
	const image = "ghcr.io/scality/metadata:9.1.0-standalone"
	path := filepath.Join(t.TempDir(), "values.yaml")
	values := "s3_metadata:\n  image: " + image + "\n"
	if err := os.WriteFile(path, []byte(values), 0o644); err != nil {
		t.Fatalf("write values.yaml: %v", err)
	}

	cfg, err := LoadEnvironmentConfig(path)
	if err != nil {
		t.Fatalf("LoadEnvironmentConfig: %v", err)
	}

	md := cfg.RecordsMetadata
	if md.Image != image {
		t.Errorf("Image = %q, want %q", md.Image, image)
	}
	wantPorts := MdPortConfig{Bucketd: 29000, Repd: 24200, RepdAdmin: 24250}
	if md.BasePorts != wantPorts {
		t.Errorf("BasePorts = %+v, want %+v", md.BasePorts, wantPorts)
	}
	if md.VFormat != Formatv0 {
		t.Errorf("VFormat = %q, want %q", md.VFormat, Formatv0)
	}
	if md.RaftSessions != 1 {
		t.Errorf("RaftSessions = %d, want 1", md.RaftSessions)
	}
	if md.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", md.LogLevel, "info")
	}
}

// The tenant destinations switch is one boolean under bucket_notifications.
func TestLoadTenantDestinationsSwitch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "values.yaml")
	values := "features:\n  bucket_notifications:\n    enabled: true\n    tenant_destinations: true\n"
	if err := os.WriteFile(path, []byte(values), 0o644); err != nil {
		t.Fatalf("write values.yaml: %v", err)
	}

	cfg, err := LoadEnvironmentConfig(path)
	if err != nil {
		t.Fatalf("LoadEnvironmentConfig: %v", err)
	}
	if !cfg.Features.BucketNotifications.TenantDestinations {
		t.Error("TenantDestinations = false, want true")
	}
}

// The switch is off by default.
func TestDefaultTenantDestinationsOff(t *testing.T) {
	if DefaultEnvironmentConfig().Features.BucketNotifications.TenantDestinations {
		t.Error("TenantDestinations = true by default, want false")
	}
}
