package router

import (
	"context"

	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	handler_api_user "github.com/AlexTrigolos/gophermart/internal/handler/api/user"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type DataBase interface {
	Register(ctx context.Context, id, login, hashed_password string) error
	Login(ctx context.Context, login string) (*model.DBUser, error)
	UserBalance(ctx context.Context, userID string) (*model.UserBalance, error)
	AddOrder(ctx context.Context, userID, orderID string) (bool, bool, error)
	UserOrders(ctx context.Context, userID string) ([]model.UserOrder, error)
	Withdraw(ctx context.Context, userID, orderID string, sum float64) error
	UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error)
}

type StatusOrder interface {
	AddOrder(orderID string) error
}

type Router struct {
	db          DataBase
	statusOrder StatusOrder
}

func NewRouter(db DataBase, statusOrder StatusOrder) *Router {
	return &Router{db: db, statusOrder: statusOrder}
}

func (gr *Router) GenerateRoutes(server *config.Server) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.ClientIPFromRemoteAddr, middleware.Recoverer, server.LoggerMiddleware, server.GzipMiddleware)

	authUser := service.NewAuthUser(gr.db, server.Signer)
	register := handler_api_user.NewRegister(authUser, server.Logger)
	login := handler_api_user.NewLogin(authUser, server.Logger)

	r.Group(func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Get("/", handler.StatusHandler)
			r.Route("/api/user", func(r chi.Router) {
				r.Post("/register", register.RegisterHandler)
				r.Post("/login", login.LoginHandler)
			})
		})
	})

	balanceService := service.NewBalanceService(gr.db)
	balance := handler_api_user.NewBalance(balanceService, server.Logger)
	withdraw := handler_api_user.NewWithdraw(balanceService, server.Logger)
	getWithdrawals := handler_api_user.NewGetWithdrawals(balanceService, server.Logger)
	orderService := service.NewOrderService(gr.db, gr.statusOrder)
	postOrder := handler_api_user.NewPostOrder(orderService, server.Logger)
	getOrders := handler_api_user.NewGetOrders(orderService, server.Logger)

	r.Group(func(r chi.Router) {
		r.Use(server.AuthMiddleware)
		r.Route("/api/user", func(r chi.Router) {
			r.Get("/balance", balance.BalanceHandler)
			r.Post("/balance/withdraw", withdraw.WithdrawHandler)
			r.Get("/withdrawals", getWithdrawals.GetWithdrawalsHandler)
			r.Post("/orders", postOrder.PostOrderHandler)
			r.Get("/orders", getOrders.GetOrdersHandler)
		})
	})

	return r
}
