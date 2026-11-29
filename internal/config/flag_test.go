package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseFlagsAndEnvs(t *testing.T) {
	tests := []struct {
		name     string
		env      [][2]string
		args     []string
		runAddr  string
		DataBase string
		wantErr  string
	}{
		{
			name:     "не указаны флаги и env",
			env:      [][2]string{},
			args:     []string{},
			runAddr:  ":8080",
			DataBase: "",
			wantErr:  "нет настроек базы данных",
		},
		{
			name:     "не указаны флаги и env, только бд",
			env:      [][2]string{{"DATABASE_URI", "env_db_string"}},
			args:     []string{},
			runAddr:  ":8080",
			DataBase: "env_db_string",
			wantErr:  "",
		},
		{
			name:     "флаги указаны но нет env",
			env:      [][2]string{},
			args:     []string{"-a=:9091", "-d=flag_db_string"},
			runAddr:  ":9091",
			DataBase: "flag_db_string",
			wantErr:  "",
		},
		{
			name:     "флаги не указаны но есть env",
			env:      [][2]string{{"RUN_ADDRESS", ":9099"}, {"DATABASE_URI", "env_db_string"}},
			args:     []string{},
			runAddr:  ":9099",
			DataBase: "env_db_string",
			wantErr:  "",
		},
		{
			name:     "флаги и env указаны",
			env:      [][2]string{{"RUN_ADDRESS", ":9099"}, {"DATABASE_URI", "env_db_string"}},
			args:     []string{"-a=:9091", "-d=flag_db_string"},
			runAddr:  ":9099",
			DataBase: "env_db_string",
			wantErr:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			savedOSArgs := os.Args
			defer func() { os.Args = savedOSArgs }()
			os.Args = append([]string{os.Args[0]}, tt.args...)

			for _, envData := range tt.env {
				os.Setenv(envData[0], envData[1])
				defer func() { os.Unsetenv(envData[0]) }()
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
