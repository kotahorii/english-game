package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kotahorii/english-game/backend/internal/app/service"
	"github.com/kotahorii/english-game/backend/internal/storage/postgres"
	httpapi "github.com/kotahorii/english-game/backend/internal/transport/httpapi"
)

const defaultDSN = "postgres://postgres:postgres@localhost:5432/english?sslmode=disable"
const defaultListenAddr = ":8080"
const shutdownTimeout = 10 * time.Second
const dbDialTimeout = 5 * time.Second
const requestTimeout = 30 * time.Second

type config struct {
	Addr        string
	DatabaseURL string
}

func main() {
	ctx := context.Background()
	cfg := loadConfig()

	pool, err := newPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	apiHandler, err := buildAPIHandler(postgres.NewStore(pool))
	if err != nil {
		log.Fatalf("configure handler: %v", err)
	}
	security := httpapi.SecurityHandlerImpl{}

	apiServer, err := httpapi.NewServer(apiHandler, security)
	if err != nil {
		log.Fatalf("failed to create api server: %v", err)
	}

	router := buildRouter(apiServer)

	server := &http.Server{
		Addr:         cfg.Addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("API server listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-shutdownCtx.Done()
	log.Println("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}

	log.Println("server stopped gracefully")
}

func loadConfig() config {
	return config{
		Addr:        envOrDefault("HTTP_ADDR", defaultListenAddr),
		DatabaseURL: envOrDefault("DATABASE_URL", defaultDSN),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func newPostgresPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	connCtx, cancel := context.WithTimeout(ctx, dbDialTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(connCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	if err := pool.Ping(connCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}

func buildAPIHandler(store *postgres.Store) (*httpapi.APIHandler, error) {
	clock := service.RealClock()
	idGen := service.RealUUID()

	quotaSvc := &service.QuotaService{
		Quotas: store.Quotas,
		Words:  store.Words,
		Clock:  clock,
	}

	registry := serviceRegistry{
		word: &service.WordService{
			Words:       store.Words,
			Contents:    store.WordContents,
			Quotas:      store.Quotas,
			Generations: store.GenerationJobs,
			ReviewCards: store.ReviewCards,
			Clock:       clock,
			UUIDs:       idGen,
		},
		review: &service.ReviewService{
			ReviewCards:     store.ReviewCards,
			ReviewSessions:  store.ReviewSessions,
			ReviewQuestions: store.ReviewQuestions,
			Words:           store.Words,
			Contents:        store.WordContents,
			Clock:           clock,
			UUIDs:           idGen,
		},
		social: &service.SocialService{
			Words:    store.Words,
			Contents: store.WordContents,
			Likes:    store.Likes,
			Reports:  store.Reports,
			Clock:    clock,
			UUIDs:    idGen,
		},
		quota: quotaSvc,
		progress: &service.ProgressService{
			Words:           store.Words,
			ReviewSessions:  store.ReviewSessions,
			ReviewQuestions: store.ReviewQuestions,
			Streaks:         store.Streaks,
			Quotas:          quotaSvc,
			Clock:           clock,
		},
	}

	return httpapi.NewAPIHandler(registry)
}

type serviceRegistry struct {
	word     *service.WordService
	review   *service.ReviewService
	social   *service.SocialService
	quota    *service.QuotaService
	progress *service.ProgressService
}

func (s serviceRegistry) Word() *service.WordService     { return s.word }
func (s serviceRegistry) Review() *service.ReviewService { return s.review }
func (s serviceRegistry) Social() *service.SocialService { return s.social }
func (s serviceRegistry) Quota() *service.QuotaService   { return s.quota }
func (s serviceRegistry) Progress() *service.ProgressService {
	return s.progress
}

func buildRouter(apiHandler http.Handler) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(requestTimeout))

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	router.Mount("/", apiHandler)
	return router
}
