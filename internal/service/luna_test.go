package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckLuna(t *testing.T) {
	tests := []struct {
		name    string
		num     string
		want    bool
		wantErr bool
	}{
		{
			name: "валидный номер",
			num:  "4532015112830366",
			want: true,
		},
		{
			name: "короткий валидный номер",
			num:  "75",
			want: true,
		},
		{
			name: "невалидный номер",
			num:  "1234567812345678",
			want: false,
		},
		{
			name:    "отрицательный номер",
			num:     "-75",
			wantErr: true,
		},
		{
			name:    "ноль",
			num:     "0",
			wantErr: true,
		},
		{
			name:    "пустой номер",
			num:     "",
			wantErr: true,
		},
		{
			name:    "номер с буквами",
			num:     "4532015112830366a",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := CheckLuna(tt.num)
			if tt.wantErr {
				require.Error(t, gotErr)
			} else {
				require.NoError(t, gotErr)
				require.Equal(t, tt.want, got)
			}
		})
	}
}
