package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTPAddr     string `yaml:"http_addr"`
	GRPCAddr     string `yaml:"grpc_addr"`
	MenuGRPCAddr string `yaml:"menu_grpc_addr"`
	DatabaseURL  string `yaml:"database_url"`
	RedisAddr    string `yaml:"redis_addr"`
	KafkaAddr    string `yaml:"kafka_addr"`
	KafkaTopic   string `yaml:"kafka_topic"`
}

func Load(name string) (Config, error) {
	path := os.Getenv("configPath")
	if path == "" {
		path = "config.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var services map[string]Config
	if err := yaml.Unmarshal(data, &services); err != nil {
		return Config{}, err
	}
	cfg, ok := services[name]
	if !ok {
		return Config{}, fmt.Errorf("service %q missing in %s", name, path)
	}
	return cfg, nil
}
