package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database               DatabaseConfig         `yaml:"database"`
	Redis                  RedisConfig            `yaml:"redis"`
	Kafka                  KafkaConfig            `yaml:"kafka"`
	BaggageServiceSettings BaggageServiceSettings `yaml:"BaggageServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type KafkaConfig struct {
	Host                 string `yaml:"host"`
	Port                 int    `yaml:"port"`
	BaggageScanTopicName string `yaml:"baggageScanTopicName"`
}

type BaggageServiceSettings struct {
	MinOwnerNameLen    int `yaml:"minOwnerNameLen"`
	MaxOwnerNameLen    int `yaml:"maxOwnerNameLen"`
	MinFlightNumberLen int `yaml:"minFlightNumberLen"`
	MaxFlightNumberLen int `yaml:"maxFlightNumberLen"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
