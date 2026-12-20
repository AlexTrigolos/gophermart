package config

import (
	"errors"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/spf13/pflag"
)

type Config struct {
	Addr        string `env:"RUN_ADDRESS"`
	DataBase    string `env:"DATABASE_URI"`
	SecretKey   string `env:"SECRET_KEY"`
	AccrualAddr string `env:"ACCRUAL_SYSTEM_ADDRESS"`
}

func ParseFlagsAndEnvs() (Config, error) {
	f := pflag.NewFlagSet("app", pflag.ExitOnError)
	config := Config{}

	// f.StringVarP(&config.Addr, "addr", "a", "", "address and port to run server")
	f.StringVarP(&config.Addr, "addr", "a", ":8080", "address and port to run server")
	f.StringVarP(&config.DataBase, "data-base", "d", "", "postgresql connection string")
	// f.StringVarP(&config.SecretKey, "secret-key", "s", "", "secret key for cookies auth")
	f.StringVarP(&config.SecretKey, "secret-key", "s", "secretKey", "secret key for cookies auth")
	f.StringVarP(&config.AccrualAddr, "accrual-system-address", "r", "", "accrual system address")
	f.Parse(os.Args[1:])

	err := env.Parse(&config)
	if err != nil {
		return config, err
	}

	configRules := [][2]string{
		// {config.Addr, "адрес и порт не указаны"},
		{config.DataBase, "нет настроек базы данных"},
		// {config.SecretKey, "секретный ключ не указан"},
		{config.AccrualAddr, "нет адреса системы расчёта начислений"},
	}
	for _, el := range configRules {
		if el[0] == "" {
			return config, errors.New(el[1])
		}
	}

	return config, nil
}
