package config

import (
	"log"
	"os"
	"strconv"
	"sync"
)

var once = sync.Once{}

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

func mustLoadConfigOnce() {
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

func MustLoadConfig() {
	once.Do(mustLoadConfigOnce)
}
