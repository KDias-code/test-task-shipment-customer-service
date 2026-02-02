package main

import (
	"fmt"
	"github.com/spf13/viper"
	"strconv"
)

type Config struct {
	DatabaseURL    string `mapstructure:"database_url"`
	GRPCPort       string `mapstructure:"grpc_port"`
	OTELEndpoint   string `mapstructure:"otel_endpoint"`
	ServiceName    string `mapstructure:"service_name"`
	ServiceVersion string `mapstructure:"service_version"`
}

func loadConfig() (*Config, error) {
	v := newViper()

	if err := readConfigFile(v); err != nil {
		return nil, err
	}

	cfg, err := parseConfig(v)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func newViper() *viper.Viper {
	v := viper.New()

	v.AutomaticEnv()

	v.SetDefault("database_url", "postgres://user:password@localhost:5432/shipments?sslmode=disable")
	v.SetDefault("grpc_port", "9090")
	v.SetDefault("otel_endpoint", "otel-collector:4317")
	v.SetDefault("service_name", "customer-service")
	v.SetDefault("service_version", "1.0.0")

	return v
}

func readConfigFile(v *viper.Viper) error {
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil
		}
		return fmt.Errorf("failed to read config file: %w", err)
	}

	return nil
}

func parseConfig(v *viper.Viper) (*Config, error) {
	var cfg Config

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("database_url is required")
	}

	if c.GRPCPort == "" {
		return fmt.Errorf("grpc_port is required")
	}

	if _, err := strconv.Atoi(c.GRPCPort); err != nil {
		return fmt.Errorf("grpc_port must be numeric: %w", err)
	}

	if c.OTELEndpoint == "" {
		return fmt.Errorf("otel_endpoint is required")
	}

	return nil
}
