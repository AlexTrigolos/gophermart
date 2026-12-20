package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseFlagsAndEnvs(t *testing.T) {
	tests := []struct {
		name        string
		env         [][2]string
		args        []string
		runAddr     string
		dataBase    string
		secretKey   string
		accrualAddr string
		wantErr     string
	}{
		// {
		// 	name:        "не указаны флаги и env runAddr",
		// 	env:         [][2]string{},
		// 	args:        []string{},
		// 	runAddr:     "",
		// 	dataBase:    "",
		// 	secretKey:   "",
		// 	accrualAddr: "",
		// 	wantErr:     "адрес и порт не указаны",
		// },
		{
			name:        "не указаны флаги и env runAddr",
			env:         [][2]string{},
			args:        []string{},
			runAddr:     ":8080",
			dataBase:    "",
			secretKey:   "secretKey",
			accrualAddr: "",
			wantErr:     "нет настроек базы данных",
		},
		// {
		// 	name:        "не указаны флаги и env dataBase",
		// 	env:         [][2]string{},
		// 	args:        []string{"-a=:9091"},
		// 	runAddr:     ":9091",
		// 	dataBase:    "",
		// 	secretKey:   "",
		// 	accrualAddr: "",
		// 	wantErr:     "нет настроек базы данных",
		// },
		{
			name:        "не указаны флаги и env dataBase",
			env:         [][2]string{},
			args:        []string{"-a=:9091"},
			runAddr:     ":9091",
			dataBase:    "",
			secretKey:   "secretKey",
			accrualAddr: "",
			wantErr:     "нет настроек базы данных",
		},
		// {
		// 	name:        "не указаны флаги и env secretKey",
		// 	env:         [][2]string{},
		// 	args:        []string{"-a=:9091", "-d=flag_db_string"},
		// 	runAddr:     ":9091",
		// 	dataBase:    "flag_db_string",
		// 	secretKey:   "",
		// 	accrualAddr: "",
		// 	wantErr:     "секретный ключ не указан",
		// },
		{
			name:        "не указаны флаги и env secretKey",
			env:         [][2]string{},
			args:        []string{"-a=:9091", "-d=flag_db_string"},
			runAddr:     ":9091",
			dataBase:    "flag_db_string",
			secretKey:   "",
			accrualAddr: "secretKey",
			wantErr:     "нет адреса системы расчёта начислений",
		},
		{
			name:        "не указаны флаги и env accrualAddr",
			env:         [][2]string{},
			args:        []string{"-a=:9091", "-d=flag_db_string", "-s=flag_secret_key"},
			runAddr:     ":9091",
			dataBase:    "flag_db_string",
			secretKey:   "flag_secret_key",
			accrualAddr: "",
			wantErr:     "нет адреса системы расчёта начислений",
		},
		{
			name: "не указаны флаги, есть env",
			env: [][2]string{
				{"RUN_ADDRESS", ":9099"},
				{"DATABASE_URI", "env_db_string"},
				{"SECRET_KEY", "env_secret_key"},
				{"ACCRUAL_SYSTEM_ADDRESS", "env_accrual_addr"},
			},
			args:        []string{},
			runAddr:     ":9099",
			dataBase:    "env_db_string",
			secretKey:   "env_secret_key",
			accrualAddr: "env_accrual_addr",
			wantErr:     "",
		},
		{
			name:        "не указаны env, есть флаги",
			env:         [][2]string{},
			args:        []string{"-a=:9091", "-d=flag_db_string", "-s=flag_secret_key", "-r=flag_accrual_addr"},
			runAddr:     ":9091",
			dataBase:    "flag_db_string",
			secretKey:   "flag_secret_key",
			accrualAddr: "flag_accrual_addr",
			wantErr:     "",
		},
		{
			name: "указаны флаги и env",
			env: [][2]string{
				{"RUN_ADDRESS", ":9099"},
				{"DATABASE_URI", "env_db_string"},
				{"SECRET_KEY", "env_secret_key"},
				{"ACCRUAL_SYSTEM_ADDRESS", "env_accrual_addr"},
			},
			args:        []string{"-a=:9091", "-d=flag_db_string", "-s=flag_secret_key", "-r=flag_accrual_addr"},
			runAddr:     ":9099",
			dataBase:    "env_db_string",
			secretKey:   "env_secret_key",
			accrualAddr: "env_accrual_addr",
			wantErr:     "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			savedOSArgs := os.Args
			defer func() { os.Args = savedOSArgs }()
			os.Args = append([]string{os.Args[0]}, tt.args...)

			for _, envData := range tt.env {
				t.Setenv(envData[0], envData[1])
			}

			config, err := ParseFlagsAndEnvs()
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.runAddr, config.Addr)
				assert.Equal(t, tt.dataBase, config.DataBase)
				assert.Equal(t, tt.secretKey, config.SecretKey)
				assert.Equal(t, tt.accrualAddr, config.AccrualAddr)
			}
		})
	}
}
