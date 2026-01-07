package config

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Addr string `json:"address" validate:"true"`
}

// env-default:"production"
type Config struct {
	Env         string `json:"env" validate:"true"`
	StoragePath string `json:"strorage_path" validate:"true"`
	HTTPServer  HTTPServer
}

func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")
	fmt.Println("patt", configPath)
	if configPath == "" {
		flags := flag.String("config", "", "path to the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("Config path not set ")
		}

	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file not found: %s", configPath)
	}
	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("can not read config file :%s", err.Error())
	}

	return &cfg
}
