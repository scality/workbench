package main

import (
	"fmt"
	"os"

	"dario.cat/mergo"
	"gopkg.in/yaml.v3"
)

type RuntimeConfig struct {
	EnvDir  string
	EnvName string
}

const (
	DefaultEnvDir  = "./env"
	DefaultEnvName = "default"
)

func RuntimeConfigFromFlags(envDir, envName string) RuntimeConfig {
	if envDir == "" {
		v := os.Getenv("WORKBENCH_ENV_DIR")
		if v != "" {
			envDir = v
		} else {
			envDir = DefaultEnvDir
		}
	}

	if envName == "" {
		v := os.Getenv("WORKBENCH_ENV_NAME")
		if v != "" {
			envName = v
		} else {
			envName = DefaultEnvName
		}
	}

	return RuntimeConfig{
		EnvDir:  envDir,
		EnvName: envName,
	}
}

type EnvironmentConfig struct {
	Global          GlobalConfig         `yaml:"global"`
	Features        FeatureConfig        `yaml:"features"`
	Cloudserver     CloudserverConfig    `yaml:"cloudserver"`
	S3Metadata      MetadataConfig       `yaml:"s3_metadata"`
	Backbeat        BackbeatConfig       `yaml:"backbeat"`
	Vault           VaultConfig          `yaml:"vault"`
	Scuba           ScubaConfig          `yaml:"scuba"`
	ScubaMetadata   MetadataConfig       `yaml:"scuba_metadata"`
	RecordsMetadata MetadataConfig       `yaml:"records_metadata"`
	Kafka           KafkaConfig          `yaml:"kafka"`
	Zookeeper       ZookeeperConfig      `yaml:"zookeeper"`
	Redis           RedisConfig          `yaml:"redis"`
	Utapi           UtapiConfig          `yaml:"utapi"`
	MigrationTools  MigrationToolsConfig `yaml:"migration_tools"`
	Clickhouse      ClickhouseConfig     `yaml:"clickhouse"`
	Fluentbit       FluentbitConfig      `yaml:"fluentbit"`
	Nginx           NginxConfig          `yaml:"nginx"`

	HostUID int `yaml:"-"`
	HostGID int `yaml:"-"`
}

type GlobalConfig struct {
	LogLevel string `yaml:"log_level"`
}

type FeatureConfig struct {
	Scuba                  ScubaFeatureConfig                  `yaml:"scuba"`
	BucketNotifications    BucketNotificationsFeatureConfig    `yaml:"bucket_notifications"`
	CrossRegionReplication CrossRegionReplicationFeatureConfig `yaml:"cross_region_replication"`
	Utapi                  UtapiFeatureConfig                  `yaml:"utapi"`
	Migration              MigrationFeatureConfig              `yaml:"migration"`
	AccessLogging          AccessLoggingFeatureConfig          `yaml:"access_logging"`
	S3Frontend             S3FrontendFeatureConfig             `yaml:"s3_frontend"`
	Lifecycle              LifecycleFeatureConfig              `yaml:"lifecycle"`
	RateLimiting           RateLimitingFeatureConfig           `yaml:"rate_limiting"`
}

type S3FrontendFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type ScubaFeatureConfig struct {
	Enabled           bool `yaml:"enabled"`
	EnableServiceUser bool `yaml:"enable_service_user"`
}

type BucketNotificationsFeatureConfig struct {
	Enabled         bool `yaml:"enabled"`
	DestinationAuth struct {
		Type     string `yaml:"type"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"destinationAuth"`
	// TenantDestinations enables the CloudServer destination API, where
	// each account manages its own notification destinations. The
	// destination records live in their own metadata cluster.
	TenantDestinations bool `yaml:"tenant_destinations"`
}

type CrossRegionReplicationFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type UtapiFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
	V2      bool `yaml:"v2"`
}

type MigrationFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type CloudserverConfig struct {
	Image                       string `yaml:"image"`
	EnableNullVersionCompatMode bool   `yaml:"enableNullVersionCompatMode"`
	LogLevel                    string `yaml:"log_level"`
}

type BackbeatConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type VaultConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type UtapiConfig struct {
	Image       string `yaml:"image"`
	Warp10Image string `yaml:"warp10_image"`
	LogLevel    string `yaml:"log_level"`
}

type MigrationToolsConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type VFormat string

func (vf VFormat) String() string {
	return string(vf)
}

func (vf VFormat) MarshalJSON() ([]byte, error) {
	return []byte(`"` + string(vf) + `"`), nil
}

func (vf *VFormat) UnmarshalJSON(data []byte) error {
	str := string(data)
	switch str {
	case `"v0"`:
		*vf = Formatv0
	case `"v1"`:
		*vf = Formatv1
	default:
		return fmt.Errorf("unknown version format %s", str)
	}
	return nil
}

func (vf VFormat) MarshalYAML() (interface{}, error) {
	return string(vf), nil
}

func (vf *VFormat) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}
	switch str {
	case "v0":
		*vf = Formatv0
	case "v1":
		*vf = Formatv1
	default:
		return fmt.Errorf("unknown version format %s", str)
	}
	return nil
}

const (
	Formatv0 VFormat = "v0"
	Formatv1 VFormat = "v1"
)

type MetadataConfig struct {
	Image        string           `yaml:"image"`
	RaftSessions int              `yaml:"raft_sessions"`
	BasePorts    MdPortConfig     `yaml:"base_ports"`
	LogLevel     string           `yaml:"log_level"`
	VFormat      VFormat          `yaml:"vformat"`
	Migration    *MigrationConfig `yaml:"migration"`
}

type MdPortConfig struct {
	Bucketd   uint16 `yaml:"bucketd"`
	Repd      uint16 `yaml:"repd"`
	RepdAdmin uint16 `yaml:"repdAdmin"`
}

type MigrationConfig struct {
	Deploy    bool         `yaml:"deploy"`
	BasePorts MdPortConfig `yaml:"base_ports"`
}

type ScubaConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type KafkaConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type ZookeeperConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type RedisConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type ClickhouseConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type FluentbitConfig struct {
	Image    string `yaml:"image"`
	LogLevel string `yaml:"log_level"`
}

type AccessLoggingFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type NginxConfig struct {
	Image    string `yaml:"image"`
	HTTPPort uint16 `yaml:"http_port"`
	SSLPort  uint16 `yaml:"ssl_port"`
}

type LifecycleFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type RateLimitingFeatureConfig struct {
	Enabled bool                      `yaml:"enabled"`
	Bucket  RateLimitingDefaultLimits `yaml:"bucket"`
	Account RateLimitingDefaultLimits `yaml:"account"`
	Error   RateLimitingErrorConfig   `yaml:"error"`
}

type RateLimitingDefaultLimits struct {
	RequestsPerSecond *RateLimitingLimitConfig `yaml:"requests_per_second"`
	ConfigCacheTTL    int                      `yaml:"config_cache_ttl"`
}

type RateLimitingLimitConfig struct {
	Limit         int `yaml:"limit"`
	BurstCapacity int `yaml:"burst_capacity"`
}

type RateLimitingErrorConfig struct {
	StatusCode int    `yaml:"status_code"`
	Code       string `yaml:"code"`
	Message    string `yaml:"message"`
}

func DefaultEnvironmentConfig() EnvironmentConfig {
	return EnvironmentConfig{
		Global: GlobalConfig{
			LogLevel: "info",
		},
		Features: FeatureConfig{
			BucketNotifications: BucketNotificationsFeatureConfig{
				DestinationAuth: struct {
					Type     string `yaml:"type"`
					Username string `yaml:"username"`
					Password string `yaml:"password"`
				}{
					Type: "none",
				},
			},
			Utapi: UtapiFeatureConfig{
				Enabled: false,
			},
			Migration: MigrationFeatureConfig{
				Enabled: false,
			},
			CrossRegionReplication: CrossRegionReplicationFeatureConfig{
				Enabled: false,
			},
			AccessLogging: AccessLoggingFeatureConfig{
				Enabled: false,
			},
			Lifecycle: LifecycleFeatureConfig{
				Enabled: false,
			},
			RateLimiting: RateLimitingFeatureConfig{
				Enabled: false,
				Bucket: RateLimitingDefaultLimits{
					ConfigCacheTTL: 30000,
				},
				Account: RateLimitingDefaultLimits{
					ConfigCacheTTL: 30000,
				},
				Error: RateLimitingErrorConfig{
					StatusCode: 429,
					Code:       "SlowDown",
					Message:    "Rate limit exceeded. Please try again later.",
				},
			},
		},
		Cloudserver: CloudserverConfig{},
		S3Metadata: MetadataConfig{
			VFormat: Formatv1,
			BasePorts: MdPortConfig{
				Bucketd:   9000,
				Repd:      4200,
				RepdAdmin: 4250,
			},
			RaftSessions: 3,
			Migration: &MigrationConfig{
				Deploy: false,
				BasePorts: MdPortConfig{
					Bucketd:   9001,
					Repd:      4700,
					RepdAdmin: 4750,
				},
			},
		},
		Backbeat: BackbeatConfig{},
		Vault:    VaultConfig{},
		Scuba:    ScubaConfig{},
		ScubaMetadata: MetadataConfig{
			VFormat: Formatv0,
			BasePorts: MdPortConfig{
				Bucketd:   19000,
				Repd:      14200,
				RepdAdmin: 14250,
			},
			RaftSessions: 1,
		},
		RecordsMetadata: MetadataConfig{
			VFormat: Formatv0,
			BasePorts: MdPortConfig{
				Bucketd:   29000,
				Repd:      24200,
				RepdAdmin: 24250,
			},
			RaftSessions: 1,
		},
		Utapi:          UtapiConfig{},
		MigrationTools: MigrationToolsConfig{},
		Clickhouse:     ClickhouseConfig{},
		Fluentbit:      FluentbitConfig{},
		Nginx: NginxConfig{
			HTTPPort: 80,
			SSLPort:  443,
		},
	}
}

func LoadEnvironmentConfig(path string) (EnvironmentConfig, error) {
	cfg := DefaultEnvironmentConfig()
	cfg.HostUID = os.Getuid()
	cfg.HostGID = os.Getgid()

	if path == "" {
		return cfg, nil
	}

	// Read the config file
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse the YAML into a temporary config
	var fileCfg EnvironmentConfig
	if err := yaml.Unmarshal(data, &fileCfg); err != nil {
		return cfg, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Merge the configs, only overriding non-empty fields
	if err := mergo.Merge(&cfg, fileCfg, mergo.WithOverride); err != nil {
		return cfg, fmt.Errorf("failed to merge configs: %w", err)
	}

	// Set the log level for each component that doesn't have one already set
	if cfg.Cloudserver.LogLevel == "" {
		cfg.Cloudserver.LogLevel = cfg.Global.LogLevel
	}

	if cfg.S3Metadata.LogLevel == "" {
		cfg.S3Metadata.LogLevel = cfg.Global.LogLevel
	}
	// deploy the migration metadata map and bucketds if enabled
	if cfg.Features.Migration.Enabled {
		cfg.S3Metadata.Migration.Deploy = true
	}

	if cfg.Backbeat.LogLevel == "" {
		cfg.Backbeat.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Vault.LogLevel == "" {
		cfg.Vault.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Scuba.LogLevel == "" {
		cfg.Scuba.LogLevel = cfg.Global.LogLevel
	}

	if cfg.ScubaMetadata.LogLevel == "" {
		cfg.ScubaMetadata.LogLevel = cfg.Global.LogLevel
	}

	// An environment created before the records metadata cluster existed
	// has no records_metadata block: use the S3 metadata image.
	if cfg.RecordsMetadata.Image == "" {
		cfg.RecordsMetadata.Image = cfg.S3Metadata.Image
	}

	if cfg.RecordsMetadata.LogLevel == "" {
		cfg.RecordsMetadata.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Kafka.LogLevel == "" {
		cfg.Kafka.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Zookeeper.LogLevel == "" {
		cfg.Zookeeper.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Redis.LogLevel == "" {
		cfg.Redis.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Utapi.LogLevel == "" {
		cfg.Utapi.LogLevel = cfg.Global.LogLevel
	}

	if cfg.MigrationTools.LogLevel == "" {
		cfg.MigrationTools.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Clickhouse.LogLevel == "" {
		cfg.Clickhouse.LogLevel = cfg.Global.LogLevel
	}

	if cfg.Fluentbit.LogLevel == "" {
		cfg.Fluentbit.LogLevel = cfg.Global.LogLevel
	}

	return cfg, nil
}
