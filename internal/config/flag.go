package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/spf13/pflag"
)

const SecretKeyBytes = 32

type Config struct {
	Addr        string `env:"RUN_ADDRESS"`
	DataBase    string `env:"DATABASE_URI"`
	SecretKey   string `env:"SECRET_KEY"`
	AccrualAddr string `env:"ACCRUAL_SYSTEM_ADDRESS"`
}

func ParseFlagsAndEnvs() (Config, error) {
	f := pflag.NewFlagSet("app", pflag.ContinueOnError)
	flags := Config{}
	f.StringVarP(&flags.Addr, "addr", "a", "", "address and port to run server")
	f.StringVarP(&flags.DataBase, "data-base", "d", "", "postgresql connection string")
	f.StringVarP(&flags.SecretKey, "secret-key", "s", "", "secret key for cookies auth")
	f.StringVarP(&flags.AccrualAddr, "accrual-system-address", "r", "", "accrual system address")
	err := f.Parse(os.Args[1:])
	if err != nil {
		return flags, err
	}

	envs := Config{}
	err = env.Parse(&envs)
	if err != nil {
		return envs, err
	}

	config := Config{
		Addr:        pick(flags.Addr, envs.Addr),
		DataBase:    pick(flags.DataBase, envs.DataBase),
		SecretKey:   pick(flags.SecretKey, envs.SecretKey),
		AccrualAddr: pick(flags.AccrualAddr, envs.AccrualAddr),
	}

	configRules := [][2]string{
		{config.Addr, "адрес и порт не указаны"},
		{config.DataBase, "нет настроек базы данных"},
		{config.AccrualAddr, "нет адреса системы расчёта начислений"},
	}
	for _, el := range configRules {
		if el[0] == "" {
			return config, errors.New(el[1])
		}
	}

	if config.SecretKey == "" {
		config.SecretKey, err = generateSecretKey()
		if err != nil {
			return config, err
		}
	}

	return config, nil
}

func pick(flagValue, envValue string) string {
	if flagValue != "" {
		return flagValue
	}
	return envValue
}

func generateSecretKey() (string, error) {
	buf := make([]byte, SecretKeyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("не удалось получить случайные байты: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
