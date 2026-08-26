package config

import (
	"flag"
)

func Load(args []string) (Config, error) {
	cfg := Default()
	fs := flag.NewFlagSet("dredgeship", flag.ContinueOnError)
	addr := fs.String("addr", cfg.Addr, "")
	port := fs.Int("port", cfg.Port, "")
	data := fs.String("data", cfg.DataDir, "")
	web := fs.String("web", cfg.WebDir, "")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	return Config{Addr: *addr, Port: *port, DataDir: *data, WebDir: *web}, nil
}
