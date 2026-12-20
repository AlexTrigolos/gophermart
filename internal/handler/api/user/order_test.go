package handler_api_user

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const validOrderID = "4532015112830366"

type mockPostOrderService struct {
	my, new bool
	err     error

	called  bool
	gotUser string
	gotID   string
}

func (m *mockPostOrderService) PostOrder(userID string, orderID string) (bool, bool, error) {
	m.called = true
	m.gotUser = userID
	m.gotID = orderID
	return m.my, m.new, m.err
}

// withUserID кладёт userID в контекст так же, как это делает middleware в проде.
func withUserID(userID string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), auth.CookieName, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TestNewPostOrder(t *testing.T) {
	logger := zap.NewNop()
	svc := &mockPostOrderService{}

	po := NewPostOrder(svc, logger)

	require.NotNil(t, po)
	assert.Equal(t, svc, po.orderService)
	assert.NotNil(t, po.serializer)
	assert.Equal(t, logger, po.logger)
}

func TestPostOrder_PostOrderHandler(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name        string
		body        string
		userID      string // "" — userID не кладём в контекст
		svc         *mockPostOrderService
		want        want
		wantService bool
	}{
		{
			name:        "новый заказ принят",
			body:        validOrderID,
			userID:      "user-1",
			svc:         &mockPostOrderService{my: true, new: true},
			want:        want{statusCode: http.StatusAccepted, contentType: "text/plain; charset=utf-8"},
			wantService: true,
		},
		{
			name:        "заказ уже загружен этим пользователем",
			body:        validOrderID,
			userID:      "user-1",
			svc:         &mockPostOrderService{my: true, new: false},
			want:        want{statusCode: http.StatusOK, contentType: "text/plain; charset=utf-8"},
			wantService: true,
		},
		{
			name:        "заказ принадлежит другому пользователю",
			body:        validOrderID,
			userID:      "user-1",
			svc:         &mockPostOrderService{my: false, new: false},
			want:        want{statusCode: http.StatusConflict, contentType: "text/plain; charset=utf-8", response: "Conflict\n"},
			wantService: true,
		},
		{
			name:        "нет userID в контексте — 401",
			body:        validOrderID,
			userID:      "",
			svc:         &mockPostOrderService{my: true, new: true},
			want:        want{statusCode: http.StatusUnauthorized, contentType: "text/plain; charset=utf-8", response: "Unauthorized\n"},
			wantService: false,
		},
		{
			name:        "невалидный номер (не число) — форма",
			body:        "abc",
			userID:      "user-1",
			svc:         &mockPostOrderService{my: true, new: true},
			want:        want{statusCode: http.StatusUnprocessableEntity, contentType: "text/plain; charset=utf-8", response: "номер заказа включает не только числа\n"},
			wantService: false,
		},
		{
			name:        "пустое тело — форма",
			body:        "",
			userID:      "user-1",
			svc:         &mockPostOrderService{my: true, new: true},
			want:        want{statusCode: http.StatusBadRequest, contentType: "text/plain; charset=utf-8", response: "тело запроса пустое\n"},
			wantService: false,
		},
		{
			name:        "невалидный по Луну номер — 422",
			body:        "1234567812345678",
			userID:      "user-1",
			svc:         &mockPostOrderService{err: service.ErrNotValidOrderID},
			want:        want{statusCode: http.StatusUnprocessableEntity, contentType: "text/plain; charset=utf-8", response: "Unprocessable Entity\n"},
			wantService: true,
		},
		{
			name:        "канал переполнен — 418",
			body:        validOrderID,
			userID:      "user-1",
			svc:         &mockPostOrderService{err: model.ErrChannelFull},
			want:        want{statusCode: http.StatusTeapot, contentType: "text/plain; charset=utf-8", response: "Мы сохранили заказ, но не смогли добавить на обновление статуса. Повторите попытку позже.\n"},
			wantService: true,
		},
		{
			name:        "прочая ошибка сервиса — 500",
			body:        validOrderID,
			userID:      "user-1",
			svc:         &mockPostOrderService{err: errors.New("boom")},
			want:        want{statusCode: http.StatusInternalServerError, contentType: "text/plain; charset=utf-8", response: "Internal Server Error\n"},
			wantService: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			po := PostOrder{orderService: tt.svc, logger: zap.NewNop(), serializer: serializer_api_user.NewPostOrderSerializer(zap.NewNop())}

			router := chi.NewRouter()
			if tt.userID != "" {
				router.Use(withUserID(tt.userID))
			}
			router.Post("/api/user/orders", po.PostOrderHandler)

			srv := httptest.NewServer(router)
			defer srv.Close()

			resp, err := resty.New().R().
				SetHeader("Content-Type", "text/plain").
				SetBody(tt.body).
				Post(srv.URL + "/api/user/orders")
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, string(resp.Body()))

			assert.Equal(t, tt.wantService, tt.svc.called)
			if tt.wantService {
				assert.Equal(t, "user-1", tt.svc.gotUser)
				assert.Equal(t, tt.body, tt.svc.gotID)
			}
		})
	}
}
