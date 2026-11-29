package config

import (
	"errors"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/spf13/pflag"
)

type Config struct {
	Addr     string `env:"RUN_ADDRESS"`
	DataBase string `env:"DATABASE_URI"`
}

func ParseFlagsAndEnvs() (Config, error) {
	f := pflag.NewFlagSet("app", pflag.ExitOnError)
	config := Config{}

	f.StringVarP(&config.Addr, "addr", "a", ":8080", "address and port to run server")
	f.StringVarP(&config.DataBase, "data-base", "d", "", "postgresql connection string")
	f.Parse(os.Args[1:])

	err := env.Parse(&config)
	if err != nil {
		return config, err
	}

	if config.DataBase == "" {
		return config, errors.New("нет настроек базы данных")
	}

	return config, nil
}
