package config

import (
	"log"
	"os"
)

var (
	Env         string
	ServerAddr  string
	StoragePath string
)

/*
type Config struct {
	Env         string     `yaml:"env" env:"ENV" env-required:"true"`
	StoragePath string     `yaml:"storage_path" env:"STORAGE_PATH" env-required:"true"`
	HTTPServer  HTTPServer `yaml:"http_server"`
}

type HTTPServer struct {
	Address     string        `yaml:"address" env-default:"localhost:8080"`
	Timeout     time.Duration `yaml:"timeout" env-default:"1s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"30s"`
}
*/

func MustLoadConfig() {
	Env = os.Getenv("ENV")
	if Env == "" {
		log.Fatal("env variable ENV is required!")
	}
	ServerAddr = os.Getenv("SERVER_ADDRESS")
	if ServerAddr == "" {
		log.Fatal("SERVER_ADDRESS env is required!")
	}
	StoragePath = os.Getenv("STORAGE_PATH")
	if StoragePath == "" {
		log.Fatal("STORAGE_PATH env is required!")
	}
}

/*
func MustLoadConfig() *Config {
		configPath := os.Getenv("CONFIG_PATH")
		if configPath == "" {
			log.Fatal("CONFIG_PATH environment variable not set!")
		}
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			log.Fatalf("File %s does not exist!", configPath)
		}

		var config Config

		if err := cleanenv.ReadConfig(configPath, &config); err != nil {
			log.Fatalf("Error reading config: %s", err)
		}
	return &config
}
*/
