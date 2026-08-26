package config

import "fmt"

type Config struct {
	Addr    string
	Port    int
	DataDir string
	WebDir  string
}

func Default() Config {
	return Config{Addr: "127.0.0.1", Port: 8080, DataDir: "./data", WebDir: "web"}
}

func (c Config) Listen() string {
	return fmt.Sprintf("%s:%d", c.Addr, c.Port)
}
