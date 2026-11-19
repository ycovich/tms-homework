package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"market/schema"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	// TODO: подключиться к PostgreSQL по адресу url.
	// 1. pgxpool.New(ctx, url) создаёт пул соединений, но к базе ещё не подключается.
	// 2. pool.Ping(ctx) — настоящее подключение; не вышло — закрыть пул (pool.Close()) и вернуть ошибку с контекстом
	//    (fmt.Errorf и %w). Контекст — тот, что пришёл в Connect: отменённый контекст должен давать ошибку.
	return nil, errors.New("not implemented")
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := fs.Sub(schema.Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migration locker: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}

	if _, err = provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}
