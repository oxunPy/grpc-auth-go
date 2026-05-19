package config

import (
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env           string     `yaml:"env" env-default:"local"`
	StoragePath   string     `yaml:"storage_path" env-required:"true"`
	GRPC          GRPCConfig `yaml:"grpc"`
	MigrationPath string
	TokenTTL      time.Duration `yaml:"token-ttl" env-default:"1h"`
}

type GRPCConfig struct {
	Port    int           `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

func MustLoad(env Env) *Config {
	var path string
	switch env {
	case Local:
		path = "./config/local.yaml"
	case Dev:
		path = "./config/dev.yaml"
	case Prod:
		path = "./config/prod.yaml"
	}
	if _, err := os.Stat(path); err != nil {
		panic("config file doesn't exist: " + path)
	}

	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic("cannot read config: " + err.Error())
	}

	return &cfg
}
