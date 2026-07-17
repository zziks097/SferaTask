package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
)

type Config struct {
	Env         string   `yaml:"env" env-default:"development"`
	StoragePath string   `yaml:"storage_path" env-required:"true"`
	Api         Api      `yaml:"api"`
	Database    Database `yaml:"database"`
}

type Api struct {
	URL      string `yaml:"url" env-required:"true"`
	Username string `yaml:"username" env-required:"true"`
	Password string `yaml:"password" env-required:"true"`
}

type Database struct {
	Host     string `yaml:"host" env-required:"true"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"db_name"`
}

func LoadConfig() *Config {
	var config Config

	err := cleanenv.ReadConfig("config/config.yml", &config)
	if err != nil {
		log.Fatalf("Error loading config: %s", err)
	}
	return &config
}
