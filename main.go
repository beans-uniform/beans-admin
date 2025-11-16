package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"beans/admin/internal/casbin"
	"beans/admin/internal/config"
	"beans/admin/internal/dao"
	"beans/admin/internal/jwt"
	"beans/admin/internal/logger"
	"beans/admin/internal/middleware"
	operationlogs "beans/admin/internal/operation_logs"
	"beans/admin/internal/redis_client"
	"beans/admin/internal/router"
)

var (
	casbinSyncer  *casbin.Syncer
	casbinUpdater *casbin.Updater
)

func main() {
	// setup app
	srv, err := appSetup()
	if err != nil {
		fmt.Println("Failed to setup app", err)
		panic(err)
	}

	// init signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	<-quit
	logger.Info("Shutting down server...")

	// shutdown app
	if err := appShutdown(srv); err != nil {
		logger.Errorf("Failed to shutdown app", "error", err)
		os.Exit(1)
	}
}

func appSetup() (*http.Server, error) {
	var err error
	// init config
	err = config.Init(".dev-config.toml")
	if err != nil {
		fmt.Printf("Load config file warning: %v\n", err)
		return nil, err
	}

	// init logger
	err = logger.Init(config.GlobalConfig.Logger)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		return nil, err
	}
	logger.Info("Logger initialized")

	// init jwt
	err = jwt.Init(config.GlobalConfig.JWT)
	if err != nil {
		fmt.Printf("Failed to initialize jwt: %v\n", err)
		return nil, err
	}
	logger.Info("JWT initialized")

	// init database
	err = dao.Init()
	if err != nil {
		fmt.Printf("Failed to initialize database: %v\n", err)
		return nil, err
	}
	// db, err := dao.New(context.Background(), config.GlobalConfig.Database)
	// if err != nil {
	// 	fmt.Printf("Failed to create database: %v\n", err)
	// 	return nil, nil, err
	// }
	logger.Info("Database created")

	// init operation logs
	operationlogs.Init(dao.Db)
	operationlogs.Start()
	logger.Info("Operation logs initialized")

	// init casbin
	enforcer, err := casbin.Init(dao.Db, "./rbac_model.conf")
	if err != nil {
		fmt.Printf("Failed to initialize casbin: %v\n", err)
		return nil, err
	}
	logger.Info("Casbin enforcer initialized")

	// create casbin manager
	casbinManager := casbin.NewManager(enforcer, dao.Db.GetDB())
	logger.Info("Casbin manager created")

	// initialize casbin middleware
	middleware.InitCasbinManager(casbinManager)
	logger.Info("Casbin middleware initialized")

	// create casbin updater for immediate updates
	updaterConfig := casbin.DefaultUpdaterConfig()
	casbinUpdater = casbin.NewUpdater(casbinManager, updaterConfig)
	casbinUpdater.Start(2) // Start 2 worker goroutines
	middleware.InitCasbinUpdater(casbinUpdater)
	logger.Info("Casbin updater started")

	// start casbin auto sync
	syncConfig := casbin.DefaultSyncConfig() // Use QuickSyncConfig() for development
	casbinSyncer = casbin.NewSyncer(casbinManager, syncConfig)
	casbinSyncer.Start()
	logger.Info("Casbin auto sync started")

	// init redis
	err = redis_client.InitManager(context.Background(), config.GlobalConfig.Redis)
	if err != nil {
		fmt.Printf("Failed to initialize redis: %v\n", err)
		return nil, err
	}
	logger.Info("Redis initialized")

	// init black list management
	err = jwt.InitJWTBlackListManagement()
	if err != nil {
		fmt.Printf("Failed to initialize black list management: %v\n", err)
		return nil, err
	}
	logger.Info("Black list management initialized")

	// create http server
	srv := &http.Server{
		Addr:    config.GlobalConfig.Server.Address,
		Handler: router.NewRouter(),
	}

	// start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Errorf("Failed to start server", "error", err)
			panic(err)
		}
	}()

	return srv, nil
}

func appShutdown(srv *http.Server) error {
	// create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// stop operation logs
	operationlogs.Stop()
	logger.Info("Operation logs stopped")

	// stop casbin updater
	if casbinUpdater != nil {
		casbinUpdater.Stop()
		logger.Info("Casbin updater stopped")
	}

	// stop casbin syncer
	if casbinSyncer != nil {
		casbinSyncer.Stop()
		logger.Info("Casbin syncer stopped")
	}

	// shutdown server first
	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown", "error", err)
	}
	logger.Info("Server shutdown success")

	// close database connection
	if err := dao.Db.Close(); err != nil {
		logger.Errorf("Failed to close database", "error", err)
	}
	logger.Info("Database closed")

	// close redis connection
	if err := redis_client.GetManager().Close(); err != nil {
		logger.Errorf("Failed to close redis", "error", err)
	}
	logger.Info("Redis closed")

	// server exited
	logger.Info("Server exited")
	return nil
}
