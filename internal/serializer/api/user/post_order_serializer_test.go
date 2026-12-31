package serializerapiuser

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPostOrderSerializer(t *testing.T) {
	s := NewPostOrderSerializer()

	require.NotNil(t, s)
}

func TestPostOrderSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
	}
	tests := []struct {
		name string
		new  bool
		want want
	}{
		{
			name: "новый заказ — 202",
			new:  true,
			want: want{
				statusCode:  http.StatusAccepted,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name: "существующий заказ — 200",
			new:  false,
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewPostOrderSerializer()
			w := httptest.NewRecorder()

			s.Serialize(w, tt.new)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
		})
	}
}
