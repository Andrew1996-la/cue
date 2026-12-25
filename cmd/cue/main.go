package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_logger "github.com/Andrew1996-la/cue/interanl/core/logger"
	core_postgres_pool "github.com/Andrew1996-la/cue/interanl/core/repostitory/postgres/pool"
	core_http_middleware "github.com/Andrew1996-la/cue/interanl/core/transport/http/middleware"
	core_http_server "github.com/Andrew1996-la/cue/interanl/core/transport/http/server"
	users_postgres_repository "github.com/Andrew1996-la/cue/interanl/features/users/repository/postgres"
	user_service "github.com/Andrew1996-la/cue/interanl/features/users/service"
	users_transport_http "github.com/Andrew1996-la/cue/interanl/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	// инициализация логгера
	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("err init logger: ", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("init postgres connection pool")
	connectionPool, err := core_postgres_pool.NewConnectionPool(ctx, core_postgres_pool.NewConfigMust())
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer connectionPool.Close()

	logger.Debug("init feature", zap.String("feature", "users"))
	userRepository := users_postgres_repository.NewUserRepository(connectionPool)
	userService := user_service.NewUserService(userRepository)
	userHttpTransport := users_transport_http.NewUserHTTPHandler(userService)

	logger.Debug("init HTTP server")
	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)
	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.APIVersion1)
	apiVersionRouter.RegisterApiVersionRouter(userHttpTransport.Routes()...)
	httpServer.RegisterAPIRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("failed run http server", zap.Error(err))
	}
}
