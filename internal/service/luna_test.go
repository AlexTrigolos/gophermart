package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckLuna(t *testing.T) {
	tests := []struct {
		name    string
		str     string
		want    bool
		wantErr bool
	}{
		{
			name: "валидный номер",
			str:  "4532015112830366",
			want: true,
		},
		{
			name: "короткий валидный номер",
			str:  "75",
			want: true,
		},
		{
			name: "невалидный номер",
			str:  "1234567812345678",
			want: false,
		},
		{
			name:    "отрицательный номер",
			str:     "-75",
			wantErr: true,
		},
		{
			name:    "ноль",
			str:     "0",
			wantErr: true,
		},
		{
			name:    "не число",
			str:     "abcd",
			wantErr: true,
		},
		{
			name:    "пустая строка",
			str:     "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := CheckLuna(tt.str)
			if tt.wantErr {
				require.Error(t, gotErr)
			} else {
				require.NoError(t, gotErr)
				require.Equal(t, tt.want, got)
			}
		})
	}
}
