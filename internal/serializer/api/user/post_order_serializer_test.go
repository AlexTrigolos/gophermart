package serializer_api_user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewPostOrderSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewPostOrderSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
}

func TestPostOrderSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name string
		my   bool
		new  bool
		err  error
		want want
	}{
		{
			name: "новый заказ — 202",
			my:   true,
			new:  true,
			want: want{statusCode: http.StatusAccepted, contentType: "text/plain; charset=utf-8"},
		},
		{
			name: "заказ уже загружен этим пользователем — 200",
			my:   true,
			new:  false,
			want: want{statusCode: http.StatusOK, contentType: "text/plain; charset=utf-8"},
		},
		{
			name: "заказ принадлежит другому пользователю — 409",
			my:   false,
			new:  false,
			want: want{statusCode: http.StatusConflict, contentType: "text/plain; charset=utf-8", response: "Conflict\n"},
		},
		{
			name: "невалидный по Луну номер — 422",
			my:   true,
			new:  true,
			err:  service.ErrNotValidOrderID,
			want: want{statusCode: http.StatusUnprocessableEntity, contentType: "text/plain; charset=utf-8", response: "Unprocessable Entity\n"},
		},
		{
			name: "канал переполнен — 418",
			my:   true,
			new:  true,
			err:  model.ErrChannelFull,
			want: want{statusCode: http.StatusTeapot, contentType: "text/plain; charset=utf-8", response: "Мы сохранили заказ, но не смогли добавить на обновление статуса. Повторите попытку позже.\n"},
		},
		{
			name: "прочая ошибка сервиса — 500",
			my:   true,
			new:  true,
			err:  errors.New("boom"),
			want: want{statusCode: http.StatusInternalServerError, contentType: "text/plain; charset=utf-8", response: "Internal Server Error\n"},
		},
		{
			name: "ошибка сервиса важнее чужого заказа — 422",
			my:   false,
			new:  false,
			err:  service.ErrNotValidOrderID,
			want: want{statusCode: http.StatusUnprocessableEntity, contentType: "text/plain; charset=utf-8", response: "Unprocessable Entity\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewPostOrderSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, tt.my, tt.new, tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}