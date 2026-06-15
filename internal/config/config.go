package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type DBConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type ReportConfig struct {
	OutputPath          string `yaml:"output_path"`
	ChunkSize           int    `yaml:"chunk_size"`
	PollIntervalSeconds int    `yaml:"poll_interval_seconds"`
	StuckTimeoutMinutes int    `yaml:"stuck_timeout_minutes"`
}

type Config struct {
	ReportDB DBConfig     `yaml:"report_db"`
	OutboxDB DBConfig     `yaml:"outbox_db"`
	Report   ReportConfig `yaml:"report"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Report.ChunkSize <= 0 {
		cfg.Report.ChunkSize = 10_000
	}
	if cfg.Report.PollIntervalSeconds <= 0 {
		cfg.Report.PollIntervalSeconds = 30
	}
	if cfg.Report.StuckTimeoutMinutes <= 0 {
		cfg.Report.StuckTimeoutMinutes = 30
	}
	if cfg.ReportDB.MaxOpenConns <= 0 {
		cfg.ReportDB.MaxOpenConns = 5
	}
	if cfg.ReportDB.MaxIdleConns <= 0 {
		cfg.ReportDB.MaxIdleConns = 2
	}
	if cfg.OutboxDB.MaxOpenConns <= 0 {
		cfg.OutboxDB.MaxOpenConns = 10
	}
	if cfg.OutboxDB.MaxIdleConns <= 0 {
		cfg.OutboxDB.MaxIdleConns = 5
	}
}
