package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)


type Config struct {
	Redis struct {
		Host string `yaml:"host"`
		Port int `yaml:"port"`
		DB int `yaml:"db"`
		PoolSize int `yaml:"pool_size"`
	} `yaml:"redis"`

	Workers struct {
		Count int `yaml:"count"`
		TimeoutSeconds int `yaml:"timeout_seconds"`
		RetryAttempts int `yaml:"retry_attempts"`
	} `yaml:"workers"`

	Queue struct {
		Name string `yaml:"name"`
		MaxSize int `yaml:"max_size"`
	} `yaml:"queue"`

	Logging struct {
		Level string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`

	Monitoring struct {
		Enabled bool `yaml:"enabled"`
		RefreshIntervalSeconds int `yaml:"refresh_interval_seconds"`
	} `yaml:"monitoring"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config 
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func GetDefaultConfig() *Config {
	cfg := &Config{}
	cfg.Redis.Host = "localhost"
	cfg.Redis.Port = 6379
	cfg.Redis.DB = 0
	cfg.Redis.PoolSize = 10

	cfg.Workers.Count = 3
	cfg.Workers.TimeoutSeconds = 5
	cfg.Workers.RetryAttempts = 3

	cfg.Queue.Name = "task_queue"
	cfg.Queue.MaxSize = 1000


	cfg.Logging.Level = "info"
	cfg.Logging.Format = "text"

	cfg.Monitoring.Enabled = true
	cfg.Monitoring.RefreshIntervalSeconds = 5

	return cfg
}
