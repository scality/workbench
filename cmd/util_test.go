package main

import (
	"slices"
	"testing"
)

func TestGetComposeProfiles(t *testing.T) {
	tests := []struct {
		name   string
		parent bool
		sub    bool
		want   []string
	}{
		{name: "default config", want: []string{"base"}},
		{name: "bucket notifications", parent: true, want: []string{"base", "feature-notifications"}},
		{
			name:   "tenant destinations",
			parent: true,
			sub:    true,
			want:   []string{"base", "feature-notifications", "feature-tenant-destinations"},
		},
		// The tenant destinations profile needs bucket notifications.
		{name: "tenant destinations without notifications", sub: true, want: []string{"base"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultEnvironmentConfig()
			cfg.Features.BucketNotifications.Enabled = tt.parent
			cfg.Features.BucketNotifications.TenantDestinations = tt.sub

			if got := getComposeProfiles(cfg); !slices.Equal(got, tt.want) {
				t.Errorf("getComposeProfiles() = %v, want %v", got, tt.want)
			}
		})
	}
}
