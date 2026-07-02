package config

import (
	"log"
	"os"
	"strconv"
)

var (
	Env         string
	ServerAddr  string
	StoragePath string

	RedisHost string
	RedisPort string
	RedisUser string
	RedisPass string
	RedisDB   int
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
	RedisHost = os.Getenv("REDIS_HOST")
	if RedisHost == "" {
		log.Fatal("REDIS_HOST env is required!")
	}
	RedisPort = os.Getenv("REDIS_PORT")
	if RedisPort == "" {
		log.Fatal("REDIS_PORT env is required!")
	}
	RedisUser = os.Getenv("REDIS_USER")
	if RedisUser == "" {
		log.Fatal("REDIS_USER env is required!")
	}
	RedisPass = os.Getenv("REDIS_PASS")
	if RedisPass == "" {
		log.Fatal("REDIS_PASS env is required!")
	}
	var err error
	RedisDB, err = strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		log.Fatal("Invalid REDIS_DB env!")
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
