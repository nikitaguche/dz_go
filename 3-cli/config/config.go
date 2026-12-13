package config

import "os"

type Config struct {
	Key string
}

func GetKey() *Config{
	res := os.Getenv("KEY")
	return &Config{
		Key: res,
	}
}
