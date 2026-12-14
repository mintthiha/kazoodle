package postgres

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// migrationFiles holds the SQL files themselves. The go:embed line below is an
// instruction to the compiler, which copies them into the program, so the
// server is still one file to deploy.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// Open connects to the database at url and brings its tables up to date. It
// returns an error if the database cannot be reached before ctx expires.
//
// The pool is a set of connections shared by every request, and is safe for
// concurrent use. The caller must Close it.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configuring database: %w", err)
	}
	// New does not connect; it waits for the first query. Ask now, so that a
	// wrong address stops the server at startup instead of at the first login.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrating database: %w", err)
	}
	return pool, nil
}

// migrate applies every migration the database has not had yet, in order.
func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	// A lock held in the database, so that two servers starting together take
	// turns instead of both creating the same table.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	// goose speaks Go's standard database API, not pgx's, so it gets the same
	// pool in an adapter. Closing the adapter leaves the pool open.
	conn := stdlib.OpenDBFromPool(pool)
	defer conn.Close()

	p, err := goose.NewProvider(goose.DialectPostgres, conn, files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}
