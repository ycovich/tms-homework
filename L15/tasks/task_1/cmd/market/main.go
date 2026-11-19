package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	apihttp "market/internal/api/http"
	"market/internal/cache"
	productcache "market/internal/cache/products"
	"market/internal/config"
	categorysvc "market/internal/service/categories"
	productsvc "market/internal/service/products"
	reportsvc "market/internal/service/reports"
	reviewsvc "market/internal/service/reviews"
	"market/internal/storage/mongodb"
	mongoreviews "market/internal/storage/mongodb/reviews"
	"market/internal/storage/postgres"
	categorystore "market/internal/storage/postgres/categories"
	productstore "market/internal/storage/postgres/products"
	reportstore "market/internal/storage/postgres/reports"
	reviewstore "market/internal/storage/postgres/reviews"
	"market/internal/util/logger"
)

const (
	shutdownTimeout   = 15 * time.Second
	disconnectTimeout = 5 * time.Second
	healthcheckArg    = "healthcheck"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == healthcheckArg {
		if err := healthcheck(); err != nil {
			fmt.Fprintln(os.Stderr, err)

			os.Exit(1)
		}

		return
	}

	log := logger.New(os.Stdout)

	if err := run(log); err != nil {
		log.Error("market stopped", logger.KeyErr, err)

		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err = postgres.Migrate(ctx, pool); err != nil {
		return err
	}

	rdb, err := cache.Connect(ctx, cfg.RedisURL)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := rdb.Close(); closeErr != nil {
			log.Warn("close redis", logger.KeyErr, closeErr)
		}
	}()

	products := productsvc.New(productcache.New(productstore.New(pool), rdb, cfg.CacheTTL, log))

	var reviews *reviewsvc.Service

	if cfg.ReviewStorage == config.StorageMongoDB {
		mongoClient, connectErr := mongodb.Connect(ctx, cfg.MongoURL)
		if connectErr != nil {
			return connectErr
		}

		defer func() {
			disconnectCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), disconnectTimeout)
			defer cancel()

			if disconnectErr := mongoClient.Disconnect(disconnectCtx); disconnectErr != nil {
				log.Warn("disconnect mongodb", logger.KeyErr, disconnectErr)
			}
		}()

		reviewRepo := mongoreviews.New(mongoClient.Database(cfg.MongoDatabase))
		if err = reviewRepo.EnsureIndexes(ctx); err != nil {
			return err
		}

		reviews = reviewsvc.New(reviewRepo, products)
	} else {
		reviews = reviewsvc.New(reviewstore.New(pool), products)
	}

	log.Info("reviews storage", logger.KeyStorage, cfg.ReviewStorage)

	routes := apihttp.Routes(apihttp.Deps{
		Categories: categorysvc.New(categorystore.New(pool)),
		Products:   products,
		Reviews:    reviews,
		Reports:    reportsvc.New(reportstore.New(pool)),
		Log:        log,
	})

	server := apihttp.NewServer(cfg.HTTPAddr, routes, log)
	serveErr := make(chan error, 1)

	go func() {
		log.Info("listening", logger.KeyAddr, cfg.HTTPAddr)

		serveErr <- server.ListenAndServe()
	}()

	select {
	case err = <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	stop()
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err = server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Info("stopped gracefully")

	return nil
}
