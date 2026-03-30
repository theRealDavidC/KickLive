package config

import (
	"flag"
	"os"
)

type Config struct {
	Port    string
	DataDir string
	Secret  string
}

func Load() *Config {
	c := &Config{}
	flag.StringVar(&c.Port, "port", "8080", "server port")
	flag.StringVar(&c.DataDir, "data", "./data", "data directory for persistence")
	flag.StringVar(&c.Secret, "secret", "admin1234", "admin secret for protected routes")
	flag.Parse()

	if v := os.Getenv("PORT"); v != "" {
		c.Port = v
	}
	if v := os.Getenv("ADMIN_SECRET"); v != "" {
		c.Secret = v
	}
	return c
}
