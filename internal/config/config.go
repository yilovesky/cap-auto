package config

import "fmt"

type Config struct {
	Port string
}

func DefaultConfig() Config {
	return Config{Port: "8800"}
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%s", c.Port)
}
