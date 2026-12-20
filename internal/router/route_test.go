package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type MockedDB struct{}

func (*MockedDB) Register(ctx context.Context, id, login, hashedPassword string) error {
	return nil
}
func (*MockedDB) Login(ctx context.Context, login string) (*model.DBUser, error) {
	return &model.DBUser{ID: "1", Login: "l", Password: "p"}, nil
}
func (*MockedDB) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	return &model.UserBalance{Balance: 1, Withdrawn: 1}, nil
}
func (*MockedDB) AddOrder(ctx context.Context, userID, orderID string) (bool, bool, error) {
	return true, true, nil
}
func (*MockedDB) UserOrders(ctx context.Context, userID string) ([]model.UserOrder, error) {
	return []model.UserOrder{}, nil
}
func (*MockedDB) Withdraw(ctx context.Context, userID, orderID string, sum float64) error {
	return nil
}
func (*MockedDB) UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error) {
	return []model.UserWithdrawal{}, nil
}

type MockStatusOrder struct{}

func (*MockStatusOrder) AddOrder(orderID string) error {
	return nil
}

func TestNewRouter(t *testing.T) {
	t.Run("создать новый Router", func(t *testing.T) {
		newRouter := NewRouter(&MockedDB{}, &MockStatusOrder{})
		require.IsType(t, &Router{db: &MockedDB{}, statusOrder: &MockStatusOrder{}}, newRouter)
	})
}

func TestGenerateRoutes(t *testing.T) {
	secretKey := "secretKey"
	t.Setenv("RUN_ADDRESS", ":8080")
	t.Setenv("ACCRUAL_SYSTEM_ADDRESS", "https://google.com")
	t.Setenv("DATABASE_URI", "database_uri")
	t.Setenv("SECRET_KEY", "secretKey")

	gr := NewRouter(&MockedDB{}, &MockStatusOrder{})
	server, err := config.PrepareServer()
	server.Logger = zap.NewNop()
	require.NoError(t, err)
	router := gr.GenerateRoutes(server)

	require.NoError(t, err)

	srv := httptest.NewServer(router)
	defer srv.Close()

	t.Run("удачный сгенерировали роуты", func(t *testing.T) {
		// Get("/", handler.StatusHandler)
		// Post("/api/user/register", handlerapiuser.RegisterHandler)
		// Post("/api/user/login", handlerapiuser.LoginHandler)
		req := resty.New().R()
		requests := [3][2]string{
			{http.MethodGet, ""},
			{http.MethodPost, "/api/user/register"},
			{http.MethodPost, "/api/user/login"},
		}
		for _, request := range requests {
			resp, err := req.Execute(request[0], srv.URL+request[1])
			require.NoError(t, err)

			assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode(), "http не авторизован")
			assert.NotEqual(t, http.StatusNotFound, resp.StatusCode(), "http страница не найдена")
			assert.NotEqual(t, http.StatusInternalServerError, resp.StatusCode(), "ошибка выполнения")
		}
	})

	t.Run("удачно сгенерировали роуты с проверкой авторизации", func(t *testing.T) {
		// Post("/api/user/balance", handlerapiuser.BalanceHandler)
		// Post("/api/user/balance/withdraw", handlerapiuser.WithdrawHandler)
		// Get("/api/user/withdrawals", handlerapiuser.GetWithdrawalsHandler)
		// Post("/api/user/orders", handlerapiuser.PostOrderHandler)
		// Get("/api/user/orders", handlerapiuser.GetOrdersHandler)
		requests := [5]struct {
			method string
			path   string
		}{
			{method: http.MethodGet, path: "/api/user/balance"},
			{method: http.MethodPost, path: "/api/user/balance/withdraw"},
			{method: http.MethodGet, path: "/api/user/withdrawals"},
			{method: http.MethodPost, path: "/api/user/orders"},
			{method: http.MethodGet, path: "/api/user/orders"},
		}

		validCookie := &http.Cookie{
			Name:     string(auth.CookieName),
			Value:    auth.NewSigner(secretKey).Sign("abc"),
			Path:     "/",
			MaxAge:   auth.CookieMaxAge,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}

		testStruct := []struct {
			name   string
			cookie *http.Cookie
		}{
			{name: "удачный вход с валидной кукой", cookie: validCookie},
			{name: "без куки — 401", cookie: nil},
		}

		for _, reqCase := range requests {
			for _, testCase := range testStruct {
				t.Run(testCase.name+" "+reqCase.method+" "+reqCase.path, func(t *testing.T) {
					req := resty.New().R()

					if testCase.cookie != nil {
						req.SetCookie(testCase.cookie)
					}

					resp, err := req.Execute(reqCase.method, srv.URL+reqCase.path)
					require.NoError(t, err)

					if testCase.cookie != nil {
						assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode(), "не авторизован с кукой")
						assert.NotEqual(t, http.StatusNotFound, resp.StatusCode(), "http страница не найдена")
						assert.NotEqual(t, http.StatusInternalServerError, resp.StatusCode(), "ошибка выполнения")
					} else {
						assert.Equal(t, http.StatusUnauthorized, resp.StatusCode())
					}
				})
			}
		}
	})
}
