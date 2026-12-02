package config

import (
	"errors"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/spf13/pflag"
)

type Config struct {
	Addr      string `env:"RUN_ADDRESS"`
	DataBase  string `env:"DATABASE_URI"`
	SecretKey string `env:"SECRET_KEY"`
}

func ParseFlagsAndEnvs() (Config, error) {
	f := pflag.NewFlagSet("app", pflag.ExitOnError)
	config := Config{}

	f.StringVarP(&config.Addr, "addr", "a", ":8080", "address and port to run server")
	f.StringVarP(&config.DataBase, "data-base", "d", "", "postgresql connection string")
	f.StringVarP(&config.SecretKey, "secret-key", "s", "", "secret key for cookies auth")
	f.Parse(os.Args[1:])

	err := env.Parse(&config)
	if err != nil {
		return config, err
	}

	if config.SecretKey == "" {
		return config, errors.New("секретный ключ не указан")
	}

	if config.DataBase == "" {
		return config, errors.New("нет настроек базы данных")
	}

	return config, nil
}
