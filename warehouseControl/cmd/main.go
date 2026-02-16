package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/config"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/handler"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/repository"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/service"
	postgres "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/pkg/db"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/pkg/server"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
	"github.com/wb-go/wbf/zlog"
)

func main() {

	// make context
	ctx := context.Background()
	ctx, ctxStop := signal.NotifyContext(ctx, os.Interrupt)

	// init config
	cfg, err := config.NewConfig("", "")
	if err != nil {
		log.Fatal(err)
	}

	// init logger
	zlog.InitConsole()
	err = zlog.SetLevel(cfg.Env)
	if err != nil {
		log.Fatal(fmt.Errorf("error setting log level to '%s': %w", cfg.Env, err))
	}
	zlog.Logger.Info().
		Str("env", cfg.Env).
		Msg("Start app...")

	// strategies
	postgresRetryStrategy := config.MakeStrategy(cfg.Database.PostgresRetryConfig)

	// connect to db
	var postgresDB *dbpg.DB
	err = retry.DoContext(ctx, postgresRetryStrategy, func() error {
		var postgresConnErr error
		postgresDB, postgresConnErr = dbpg.New(cfg.Database.MasterDSN, cfg.Database.SlaveDSNs,
			&dbpg.Options{
				MaxOpenConns:    cfg.Database.MaxOpenConnections,
				MaxIdleConns:    cfg.Database.MaxIdleConnections,
				ConnMaxLifetime: time.Duration(cfg.Database.ConnectionMaxLifetimeSeconds) * time.Second,
			})
		return postgresConnErr
	})
	defer postgresDB.Master.Close()

	if err != nil {
		zlog.Logger.Fatal().
			Err(err).
			Msg("failed to connect to database")
	}

	zlog.Logger.Info().Msg("Successfully connected to PostgreSQL")

	zlog.Logger.Info().
		Str("MasterDSN", cfg.Database.MasterDSN).
		Msg("Start app...")
	// create migrations db
	migrationsPathPostgress := "file:///app/internal/migrations"
	err = postgres.MigrateUp(cfg.Database.MasterDSN, migrationsPathPostgress)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("couldn't migrate postgres on master DSN")
	}

	zlog.Logger.Info().Msg("Successfully connected to create migrations fo PSQL")

	// init repo
	storeItem := repository.NewItemRepository(postgresDB)
	storeUser := repository.NewUserRepository(postgresDB)

	// inint service
	srvItem := service.NewItemService(storeItem)
	srvUser := service.NewUserService(storeUser)
	handl := handler.NewHandler(srvItem, srvUser, cfg.HandlerConfig)
	router := handler.NewRouter(handl)

	// running server
	zlog.Logger.Info().Msg("server start")
	httpServer := server.NewHTTPServer(router)
	err = httpServer.GracefulRun(ctx, cfg.Server.Host, cfg.Server.Port)

	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Msg("failed GracefulRun server")
	}

	zlog.Logger.Info().Msg("server gracefully stopped")

	ctxStop()
	zlog.Logger.Info().Msg("background operations gracefully stopped")
}
