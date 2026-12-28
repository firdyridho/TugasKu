package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/config"
	"github.com/firdyridho/pleriva/backend/internal/db"
	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/auth"
	"github.com/firdyridho/pleriva/backend/internal/modules/categories"
	"github.com/firdyridho/pleriva/backend/internal/modules/health"
	"github.com/firdyridho/pleriva/backend/internal/modules/tasks"
	"github.com/firdyridho/pleriva/backend/internal/modules/users"
	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBMinConns)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(pool, cfg.MigrationsDir); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	queries := sqlc.New(pool)

	csrfMW := middleware.NewCSRFWithSameSite(cfg.CookieSecure, cfg.CookieSameSite)
	authMW := middleware.NewAuthWithSameSite(queries, cfg.CookieSecure, cfg.CookieSameSite)

	healthHandler := health.NewHandler(pool)
	authService := auth.NewService(pool, queries, cfg.DemoAccountEnabled)
	authHandler := auth.NewHandlerWithSameSite(authService, cfg.CookieSecure, cfg.CookieSameSite)
	usersService := users.NewService(queries)
	usersHandler := users.NewHandler(usersService)
	categoriesService := categories.NewService(pool, queries)
	categoriesHandler := categories.NewHandler(categoriesService)
	tasksService := tasks.NewService(pool, queries)
	tasksHandler := tasks.NewHandler(tasksService)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(middleware.NewCORS(cfg.FrontendOrigins))

	r.Get("/health", healthHandler.Check)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthHandler.Check)
		r.Get("/auth/csrf", csrfMW.IssueToken)

		r.Group(func(r chi.Router) {
			r.Use(csrfMW.Protect)
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
			r.Post("/auth/demo", authHandler.DemoLogin)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMW.RequireAuth)
			r.Use(csrfMW.Protect)

			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/logout", authHandler.Logout)

			r.Patch("/users/profile", usersHandler.UpdateProfile)
			r.Patch("/users/password", usersHandler.ChangePassword)
			r.Get("/users/preferences", usersHandler.GetPreferences)
			r.Patch("/users/preferences", usersHandler.UpdatePreferences)

			r.Get("/categories", categoriesHandler.List)
			r.Post("/categories", categoriesHandler.Create)
			r.Patch("/categories/{id}", categoriesHandler.Update)
			r.Patch("/categories/{id}/archive", categoriesHandler.Archive)
			r.Delete("/categories/{id}", categoriesHandler.Delete)

			r.Get("/tasks", tasksHandler.List)
			r.Get("/tasks/inbox-count", tasksHandler.InboxCount)
			r.Get("/tasks/week-summary", tasksHandler.WeekSummary)
			r.Post("/tasks", tasksHandler.Create)
			r.Get("/tasks/{id}", tasksHandler.Get)
			r.Patch("/tasks/{id}", tasksHandler.Update)
			r.Patch("/tasks/{id}/archive", tasksHandler.Archive)
			r.Delete("/tasks/{id}", tasksHandler.Delete)
			r.Post("/tasks/{id}/complete", tasksHandler.Complete)
			r.Post("/tasks/{id}/reopen", tasksHandler.Reopen)
			r.Get("/tasks/{id}/sessions", tasksHandler.ListSessions)
			r.Post("/tasks/{id}/sessions", tasksHandler.CreateSession)
			r.Patch("/work-sessions/{id}", tasksHandler.UpdateSession)
			r.Delete("/work-sessions/{id}", tasksHandler.DeleteSession)
			r.Post("/tasks/{id}/checklists", tasksHandler.CreateChecklistItem)
			r.Patch("/task-checklists/{id}", tasksHandler.UpdateChecklistItem)
			r.Delete("/task-checklists/{id}", tasksHandler.DeleteChecklistItem)
		})
	})

	listenAddr := net.JoinHostPort(cfg.BindAddr, cfg.AppPort)
	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Pleriva API listening on %s (%s)", listenAddr, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down Pleriva API gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
