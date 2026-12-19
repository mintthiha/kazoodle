// Command server starts the party-games session server: an HTTP service that
// speaks the wire protocol over WebSockets at /ws.
//
// This file only wires components together. All behaviour lives in the internal
// packages.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/authhttp"
	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore"
	"github.com/mintthiha/party-games/server/internal/games/fibblash"
	"github.com/mintthiha/party-games/server/internal/games/friendprint"
	"github.com/mintthiha/party-games/server/internal/games/imposter"
	"github.com/mintthiha/party-games/server/internal/games/lastcall"
	"github.com/mintthiha/party-games/server/internal/games/meltdown"
	"github.com/mintthiha/party-games/server/internal/games/shirts"
	"github.com/mintthiha/party-games/server/internal/games/wavelength"
	"github.com/mintthiha/party-games/server/internal/games/wordworks"
	"github.com/mintthiha/party-games/server/internal/postgres"
	"github.com/mintthiha/party-games/server/internal/room"
	"github.com/mintthiha/party-games/server/internal/ws"
)

func main() {
	addr := envOr("PG_ADDR", ":8080")
	origins := splitList(envOr("PG_ALLOWED_ORIGINS", "localhost:5173"))

	// ctx is cancelled on Ctrl-C / SIGTERM. It is the parent of every room
	// goroutine and every connection, so a clean shutdown unwinds them too.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	games := game.NewRegistry()
	games.Register("imposter", imposter.New())
	games.Register("wavelength", wavelength.New())
	games.Register("fibblash", fibblash.New())
	games.Register("shirts", shirts.New())
	games.Register("meltdown", meltdown.New())
	games.Register("friendprint", friendprint.New())
	games.Register("encore", encore.New())
	games.Register("wordworks", wordworks.New())
	games.Register("lastcall", lastcall.New())

	mgr := room.NewManager(ctx, games)

	store, closeStore, err := openStore(ctx, os.Getenv("PG_DATABASE_URL"))
	if err != nil {
		log.Fatalf("accounts: %v", err)
	}
	defer closeStore()
	accounts, err := auth.NewService(store)
	if err != nil {
		log.Fatalf("accounts: %v", err)
	}
	// Only the literal "false" turns Secure off, so a typo fails safe.
	secureCookie := envOr("PG_COOKIE_SECURE", "true") != "false"

	mux := http.NewServeMux()
	mux.Handle("/auth/", authhttp.Handler(accounts, origins, secureCookie))
	mux.Handle("/ws", ws.Handler(ctx, mgr, origins))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Shut the HTTP server down when the signal context is cancelled.
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			log.Printf("server shutdown: %v", err)
		}
	}()

	log.Printf("listening on %s (websocket at /ws), allowed origins: %v", addr, origins)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("listen: %v", err)
	}
	log.Print("stopped")
}

// openStore returns the place accounts are kept, and a function that closes it.
// With no database URL that is memory, so the server runs with nothing else
// installed.
func openStore(ctx context.Context, url string) (auth.Store, func(), error) {
	if url == "" {
		log.Print("PG_DATABASE_URL is not set: accounts are kept in memory and lost when the server stops")
		return auth.NewMemStore(), func() {}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		return nil, nil, fmt.Errorf("opening store: %w", err)
	}
	log.Print("accounts are kept in Postgres")
	return postgres.NewAccountStore(pool), pool.Close, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// splitList parses a comma-separated env value into a trimmed, non-empty slice.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
