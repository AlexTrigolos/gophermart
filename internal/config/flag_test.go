package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseFlagsAndEnvs(t *testing.T) {
	tests := []struct {
		name      string
		env       [][2]string
		args      []string
		runAddr   string
		DataBase  string
		SecretKey string
		wantErr   string
	}{
		{
			name:      "не указаны флаги и env",
			env:       [][2]string{},
			args:      []string{},
			runAddr:   ":8080",
			DataBase:  "",
			SecretKey: "",
			wantErr:   "секретный ключ не указан",
		},
		{
			name:      "не указаны флаги и env, но есть секретный ключ для подписания куки",
			env:       [][2]string{{"SECRET_KEY", "env_secret_key"}},
			args:      []string{},
			runAddr:   ":8080",
			DataBase:  "",
			SecretKey: "secret_key",
			wantErr:   "нет настроек базы данных",
		},
		{
			name:      "не указаны флаги и env, но есть секретный ключ и бд",
			env:       [][2]string{{"DATABASE_URI", "env_db_string"}, {"SECRET_KEY", "env_secret_key"}},
			args:      []string{},
			runAddr:   ":8080",
			DataBase:  "env_db_string",
			SecretKey: "env_secret_key",
			wantErr:   "",
		},
		{
			name:      "флаги указаны но нет env",
			env:       [][2]string{},
			args:      []string{"-a=:9091", "-d=flag_db_string", "-s=flag_secret_key"},
			runAddr:   ":9091",
			DataBase:  "flag_db_string",
			SecretKey: "flag_secret_key",
			wantErr:   "",
		},
		{
			name:      "флаги не указаны но есть env",
			env:       [][2]string{{"RUN_ADDRESS", ":9099"}, {"DATABASE_URI", "env_db_string"}, {"SECRET_KEY", "env_secret_key"}},
			args:      []string{},
			runAddr:   ":9099",
			DataBase:  "env_db_string",
			SecretKey: "env_secret_key",
			wantErr:   "",
		},
		{
			name:      "флаги и env указаны",
			env:       [][2]string{{"RUN_ADDRESS", ":9099"}, {"DATABASE_URI", "env_db_string"}, {"SECRET_KEY", "env_secret_key"}},
			args:      []string{"-a=:9091", "-d=flag_db_string", "-s=flag_secret_key"},
			runAddr:   ":9099",
			DataBase:  "env_db_string",
			SecretKey: "flag_secret_key",
			wantErr:   "",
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
				assert.Equal(t, tt.DataBase, config.DataBase)
			}
		})
	}
}
